package service

import (
	"errors"
	"log/slog"
	"planet/internal/dto"
	"planet/internal/model"
	"planet/internal/repository"

	"gorm.io/gorm"
)

// ErrEventNotFound는 일정이 없거나 요청자가 볼 수 없을 때 반환한다.
var ErrEventNotFound = errors.New("존재하지 않는 일정입니다")

type ReactionService interface {
	AddReaction(req *dto.AddReactionRequest) (*dto.AddReactionResponse, error)
	RemoveReaction(req *dto.RemoveReactionRequest) error
}

type reactionService struct {
	db               *gorm.DB
	reactionRepo     repository.ReactionRepository
	eventRepo        repository.EventRepository
	notificationRepo repository.NotificationRepository
	pusher           Pusher
}

func NewReactionService(
	db *gorm.DB,
	reactionRepo repository.ReactionRepository,
	eventRepo repository.EventRepository,
	notificationRepo repository.NotificationRepository,
	pusher Pusher,
) ReactionService {
	return &reactionService{
		db:               db,
		reactionRepo:     reactionRepo,
		eventRepo:        eventRepo,
		notificationRepo: notificationRepo,
		pusher:           pusher,
	}
}

func (s *reactionService) AddReaction(req *dto.AddReactionRequest) (*dto.AddReactionResponse, error) {
	reactionType := model.ReactionType(req.Type)
	if reactionType != model.ReactionTypeLike && reactionType != model.ReactionTypeCheer {
		return nil, errors.New("invalid reaction type")
	}

	// 볼 수 없는 일정에는 반응할 수 없다.
	event, err := s.eventRepo.GetVisibleEvent(req.EventID, req.UserID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrEventNotFound
	}
	if err != nil {
		return nil, err
	}

	var response *dto.AddReactionResponse
	err = s.db.Transaction(func(tx *gorm.DB) error {
		reaction := &model.Reaction{
			EventID: req.EventID,
			UserID:  req.UserID,
			Type:    reactionType,
		}
		if err := s.reactionRepo.Upsert(tx, reaction); err != nil {
			slog.Error("failed to upsert reaction",
				"event_id", req.EventID,
				"user_id", req.UserID,
				"type", req.Type,
				"error", err,
			)
			return err
		}

		// EventOwnerID 대신 event.UserID 직접 사용
		if event.UserID != req.UserID {
			n := &model.Notification{
				ReceiverID: event.UserID,
				ActorID:    req.UserID,
				TargetID:   req.EventID,
				TargetType: model.NotificationTargetTypeEvent,
				Type:       model.NotificationTypeReaction,
				IsRead:     false,
			}
			if err := s.notificationRepo.Upsert(tx, n); err != nil {
				slog.Error("failed to create reaction notification",
					"event_id", req.EventID,
					"receiver_id", event.UserID,
					"actor_id", req.UserID,
					"error", err,
				)
				return err
			}
		}

		response = &dto.AddReactionResponse{
			EventID: req.EventID,
			Type:    req.Type,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if event.UserID != req.UserID {
		s.pusher.PushFrom(event.UserID, req.UserID, model.NotificationTypeReaction, event.ID)
	}
	return response, nil
}

func (s *reactionService) RemoveReaction(req *dto.RemoveReactionRequest) error {
	reactionType := model.ReactionType(req.Type)
	if reactionType != model.ReactionTypeLike && reactionType != model.ReactionTypeCheer {
		return errors.New("invalid reaction type")
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.reactionRepo.Delete(tx, req.EventID, req.UserID, reactionType); err != nil {
			slog.Error("failed to delete reaction",
				"event_id", req.EventID,
				"user_id", req.UserID,
				"type", req.Type,
				"error", err,
			)
			return err
		}
		if err := s.notificationRepo.DeleteByActorAndEvent(tx, req.UserID, req.EventID, model.NotificationTypeReaction); err != nil {
			slog.Error("failed to delete reaction notification",
				"event_id", req.EventID,
				"actor_id", req.UserID,
				"error", err,
			)
			return err
		}
		return nil
	})
}
