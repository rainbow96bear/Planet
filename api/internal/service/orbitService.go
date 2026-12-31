package service

import (
	"cmp"
	"errors"
	"log/slog"
	"planet/internal/dto"
	"planet/internal/model"
	"planet/internal/repository"

	"gorm.io/gorm"
)

// 사용자 목록 한 번에 보여주는 최대 인원
const userListLimit = 500

var (
	ErrSelfOrbit    = errors.New("자기 자신은 Orbit할 수 없습니다")
	ErrUserNotFound = errors.New("존재하지 않는 사용자입니다")
	// 정지된 사람이다. 나중에 풀릴 수 있으므로 정지됐다고 밝히지 않는다.
	ErrUserUnavailable      = errors.New("지금은 볼 수 없는 프로필입니다")
	ErrOrbitRequestNotFound = errors.New("대기 중인 요청이 없습니다")
)

type OrbitService interface {
	// Enter는 상대의 설정에 따라 바로 Orbit하거나 요청을 보낸다. 이미 있으면 현재 상태를 반환한다.
	Enter(*dto.OrbitRequest) (*dto.OrbitStatusResponse, error)
	// Accept는 받은 요청을 수락한다. 요청을 받은 사람(OrbitedID)만 호출할 수 있어야 한다.
	Accept(*dto.OrbitRequest) error
	// Remove는 관계나 요청을 없앤다. 해제·요청 취소·거절·내보내기에 모두 쓴다.
	Remove(*dto.OrbitRequest) error
	// GetOrbiters는 나를 Orbit한 사람, GetOrbiting은 내가 Orbit한 사람이다.
	GetOrbiters(*dto.GetOrbitUsersRequest) ([]*dto.OrbitUserResponse, error)
	GetOrbiting(*dto.GetOrbitUsersRequest) ([]*dto.OrbitUserResponse, error)
}

type orbitService struct {
	db               *gorm.DB
	userRepo         repository.UserRepository
	orbitRepo        repository.OrbitRepository
	blockRepo        repository.BlockRepository
	notificationRepo repository.NotificationRepository
	pusher           Pusher
}

func NewOrbitService(
	db *gorm.DB,
	userRepo repository.UserRepository,
	orbitRepo repository.OrbitRepository,
	blockRepo repository.BlockRepository,
	notificationRepo repository.NotificationRepository,
	pusher Pusher,
) OrbitService {
	return &orbitService{db: db, userRepo: userRepo, orbitRepo: orbitRepo, blockRepo: blockRepo, notificationRepo: notificationRepo, pusher: pusher}
}

func (s *orbitService) Enter(req *dto.OrbitRequest) (*dto.OrbitStatusResponse, error) {
	if req.OrbiterID == req.OrbitedID {
		return nil, ErrSelfOrbit
	}

	target, err := s.userRepo.FindByUserId(req.OrbitedID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		slog.Error("enter orbit failed: user lookup", "orbited_id", req.OrbitedID, "error", err)
		return nil, err
	}

	if target.UserStatus != model.UserStatusActive {
		if blocked, err := s.blockRepo.Exists(nil, req.OrbitedID, req.OrbiterID); err != nil || blocked {
			return nil, cmp.Or(err, ErrUserNotFound)
		}
		return nil, ErrUserUnavailable
	}

	status, notification := model.OrbitStatusAccepted, model.NotificationTypeOrbitEntered
	if target.OrbitApproval {
		status, notification = model.OrbitStatusPending, model.NotificationTypeOrbitRequested
	}

	var created bool
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.checkBlock(tx, req.OrbiterID, req.OrbitedID); err != nil {
			return err
		}
		created, err = s.orbitRepo.Create(tx, &model.Orbit{
			OrbiterID: req.OrbiterID,
			OrbitedID: req.OrbitedID,
			Status:    status,
		})
		if err != nil {
			return err
		}
		if !created {
			status, err = s.orbitRepo.GetStatus(tx, req.OrbiterID, req.OrbitedID)
			return err
		}
		return s.notify(tx, req.OrbitedID, req.OrbiterID, notification)
	})
	if errors.Is(err, ErrUserNotFound) || errors.Is(err, ErrUserBlocked) {
		return nil, err
	}
	if err != nil {
		slog.Error("enter orbit failed", "orbiter_id", req.OrbiterID, "orbited_id", req.OrbitedID, "error", err)
		return nil, err
	}
	if created {
		s.pusher.PushFrom(req.OrbitedID, req.OrbiterID, notification, "")
	}
	return &dto.OrbitStatusResponse{OrbitStatus: status}, nil
}

// checkBlock은 차단 관계면 오류를 준다. 상대가 나를 차단했다는 사실은 알리지 않는다.
func (s *orbitService) checkBlock(tx *gorm.DB, userID, targetID string) error {
	if err := s.blockRepo.LockPair(tx, userID, targetID); err != nil {
		return err
	}
	if blocked, err := s.blockRepo.Exists(tx, targetID, userID); err != nil || blocked {
		return cmp.Or(err, ErrUserNotFound)
	}
	if blocked, err := s.blockRepo.Exists(tx, userID, targetID); err != nil || blocked {
		return cmp.Or(err, ErrUserBlocked)
	}
	return nil
}

func (s *orbitService) Accept(req *dto.OrbitRequest) error {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		accepted, err := s.orbitRepo.Accept(tx, req.OrbiterID, req.OrbitedID)
		if err != nil {
			return err
		}
		if !accepted {
			return ErrOrbitRequestNotFound
		}
		// 처리한 요청 알림은 지우고, 요청한 사람에게 수락을 알린다.
		if err := s.notificationRepo.DeleteOrbit(tx, req.OrbiterID, req.OrbitedID); err != nil {
			return err
		}
		return s.notify(tx, req.OrbiterID, req.OrbitedID, model.NotificationTypeOrbitAccepted)
	})
	if err != nil {
		if !errors.Is(err, ErrOrbitRequestNotFound) {
			slog.Error("accept orbit failed", "orbiter_id", req.OrbiterID, "orbited_id", req.OrbitedID, "error", err)
		}
		return err
	}
	s.pusher.PushFrom(req.OrbiterID, req.OrbitedID, model.NotificationTypeOrbitAccepted, "")
	return nil
}

func (s *orbitService) Remove(req *dto.OrbitRequest) error {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.orbitRepo.Delete(tx, req.OrbiterID, req.OrbitedID); err != nil {
			return err
		}
		return s.notificationRepo.DeleteOrbit(tx, req.OrbiterID, req.OrbitedID)
	})
	if err != nil {
		slog.Error("remove orbit failed", "orbiter_id", req.OrbiterID, "orbited_id", req.OrbitedID, "error", err)
	}
	return err
}

func (s *orbitService) GetOrbiters(req *dto.GetOrbitUsersRequest) ([]*dto.OrbitUserResponse, error) {
	orbiters, err := s.orbitRepo.FindOrbiters(req.UserID, req.Status, userListLimit)
	if err != nil {
		slog.Error("failed to fetch orbiters", "user_id", req.UserID, "status", req.Status, "error", err)
		return nil, err
	}
	return orbiters, nil
}

func (s *orbitService) GetOrbiting(req *dto.GetOrbitUsersRequest) ([]*dto.OrbitUserResponse, error) {
	users, err := s.orbitRepo.FindOrbiting(req.UserID, req.Status, userListLimit)
	if err != nil {
		slog.Error("failed to fetch orbiting users", "user_id", req.UserID, "status", req.Status, "error", err)
		return nil, err
	}
	return users, nil
}

func (s *orbitService) notify(tx *gorm.DB, receiverID, actorID string, nType model.NotificationType) error {
	return s.notificationRepo.Upsert(tx, &model.Notification{
		ReceiverID: receiverID,
		ActorID:    actorID,
		TargetID:   actorID,
		TargetType: model.NotificationTargetTypeUser,
		Type:       nType,
	})
}
