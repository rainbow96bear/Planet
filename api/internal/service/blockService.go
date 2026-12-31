package service

import (
	"errors"
	"log/slog"
	"planet/internal/dto"
	"planet/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrSelfBlock   = errors.New("자기 자신은 차단할 수 없습니다")
	ErrUserBlocked = errors.New("차단한 사용자입니다. 먼저 차단을 해제해 주세요")
)

type BlockService interface {
	// Block은 상대를 차단하고 두 사람 사이의 Orbit과 알림을 지운다. 상대에게는 알리지 않는다.
	Block(blockerID, blockedID string) error
	// Unblock은 차단만 푼다. 지운 Orbit은 돌아오지 않는다.
	Unblock(blockerID, blockedID string) error
	GetBlocked(blockerID string) ([]*dto.BlockedUserResponse, error)
}

type blockService struct {
	db               *gorm.DB
	userRepo         repository.UserRepository
	blockRepo        repository.BlockRepository
	orbitRepo        repository.OrbitRepository
	notificationRepo repository.NotificationRepository
}

func NewBlockService(
	db *gorm.DB,
	userRepo repository.UserRepository,
	blockRepo repository.BlockRepository,
	orbitRepo repository.OrbitRepository,
	notificationRepo repository.NotificationRepository,
) BlockService {
	return &blockService{db: db, userRepo: userRepo, blockRepo: blockRepo, orbitRepo: orbitRepo, notificationRepo: notificationRepo}
}

func (s *blockService) Block(blockerID, blockedID string) error {
	if blockerID == blockedID {
		return ErrSelfBlock
	}
	if uuid.Validate(blockedID) != nil {
		return ErrUserNotFound
	}
	if _, err := s.userRepo.FindByUserId(blockedID); errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrUserNotFound
	} else if err != nil {
		slog.Error("block failed: user lookup", "blocked_id", blockedID, "error", err)
		return err
	}

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.blockRepo.LockPair(tx, blockerID, blockedID); err != nil {
			return err
		}
		if err := s.blockRepo.Create(tx, blockerID, blockedID); err != nil {
			return err
		}
		if err := s.orbitRepo.Delete(tx, blockerID, blockedID); err != nil {
			return err
		}
		if err := s.orbitRepo.Delete(tx, blockedID, blockerID); err != nil {
			return err
		}
		return s.notificationRepo.DeleteBetween(tx, blockerID, blockedID)
	})
	if err != nil {
		slog.Error("block failed", "blocker_id", blockerID, "blocked_id", blockedID, "error", err)
		return err
	}
	slog.Info("user blocked", "blocker_id", blockerID, "blocked_id", blockedID)
	return nil
}

func (s *blockService) Unblock(blockerID, blockedID string) error {
	if uuid.Validate(blockedID) != nil {
		return nil // 차단했을 리 없는 값
	}
	if err := s.blockRepo.Delete(blockerID, blockedID); err != nil {
		slog.Error("unblock failed", "blocker_id", blockerID, "blocked_id", blockedID, "error", err)
		return err
	}
	return nil
}

func (s *blockService) GetBlocked(blockerID string) ([]*dto.BlockedUserResponse, error) {
	users, err := s.blockRepo.FindBlocked(blockerID, userListLimit)
	if err != nil {
		slog.Error("failed to fetch blocked users", "blocker_id", blockerID, "error", err)
	}
	return users, err
}
