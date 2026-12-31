package service

import (
	"context"
	"errors"
	"log/slog"
	"planet/internal/dto"
	"planet/internal/errcode"
	"planet/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BlockService interface {
	// Block은 상대를 차단하고 두 사람 사이의 Orbit과 알림을 지운다. 상대에게는 알리지 않는다.
	Block(ctx context.Context, blockerID, blockedID string) error
	// Unblock은 차단만 푼다. 지운 Orbit은 돌아오지 않는다.
	Unblock(ctx context.Context, blockerID, blockedID string) error
	GetBlocked(ctx context.Context, blockerID string) ([]*dto.BlockedUserResponse, error)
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

func (s *blockService) Block(ctx context.Context, blockerID, blockedID string) error {
	if blockerID == blockedID {
		return errcode.SelfBlock
	}
	if uuid.Validate(blockedID) != nil {
		return errcode.UserNotFound
	}
	if _, err := s.userRepo.FindByUserId(ctx, blockedID); errors.Is(err, gorm.ErrRecordNotFound) {
		return errcode.UserNotFound
	} else if err != nil {
		slog.ErrorContext(ctx, "block failed: user lookup", "blocked_id", blockedID, "error", err)
		return err
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.blockRepo.LockPair(ctx, tx, blockerID, blockedID); err != nil {
			return err
		}
		if err := s.blockRepo.Create(ctx, tx, blockerID, blockedID); err != nil {
			return err
		}
		if err := s.orbitRepo.Delete(ctx, tx, blockerID, blockedID); err != nil {
			return err
		}
		if err := s.orbitRepo.Delete(ctx, tx, blockedID, blockerID); err != nil {
			return err
		}
		return s.notificationRepo.DeleteBetween(ctx, tx, blockerID, blockedID)
	})
	if err != nil {
		slog.ErrorContext(ctx, "block failed", "blocker_id", blockerID, "blocked_id", blockedID, "error", err)
		return err
	}
	slog.InfoContext(ctx, "user blocked", "blocker_id", blockerID, "blocked_id", blockedID)
	return nil
}

func (s *blockService) Unblock(ctx context.Context, blockerID, blockedID string) error {
	if uuid.Validate(blockedID) != nil {
		return nil // 차단했을 리 없는 값
	}
	if err := s.blockRepo.Delete(ctx, blockerID, blockedID); err != nil {
		slog.ErrorContext(ctx, "unblock failed", "blocker_id", blockerID, "blocked_id", blockedID, "error", err)
		return err
	}
	return nil
}

func (s *blockService) GetBlocked(ctx context.Context, blockerID string) ([]*dto.BlockedUserResponse, error) {
	users, err := s.blockRepo.FindBlocked(ctx, blockerID, userListLimit)
	if err != nil {
		slog.ErrorContext(ctx, "failed to fetch blocked users", "blocker_id", blockerID, "error", err)
	}
	return users, err
}
