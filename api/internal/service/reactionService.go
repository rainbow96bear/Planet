package service

import (
	"context"
	"errors"
	"log/slog"
	"planet/internal/dto"
	"planet/internal/errcode"
	"planet/internal/model"
	"planet/internal/repository"

	"gorm.io/gorm"
)

// ErrEventNotFound는 일정이 없거나 요청자가 볼 수 없을 때 반환한다.

type ReactionService interface {
	AddReaction(ctx context.Context, req *dto.AddReactionRequest) (*dto.AddReactionResponse, error)
	RemoveReaction(ctx context.Context, req *dto.RemoveReactionRequest) error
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

func (s *reactionService) AddReaction(ctx context.Context, req *dto.AddReactionRequest) (*dto.AddReactionResponse, error) {
	reactionType := model.ReactionType(req.Type)
	if reactionType != model.ReactionTypeLike && reactionType != model.ReactionTypeCheer {
		return nil, errcode.BadRequest
	}

	// 볼 수 없는 일정에는 반응할 수 없다.
	event, err := s.eventRepo.GetVisibleEvent(ctx, req.EventID, req.UserID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errcode.EventNotFound
	}
	if err != nil {
		return nil, err
	}

	var response *dto.AddReactionResponse
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		reaction := &model.Reaction{
			EventID: req.EventID,
			UserID:  req.UserID,
			Type:    reactionType,
		}
		if err := s.reactionRepo.Upsert(ctx, tx, reaction); err != nil {
			slog.ErrorContext(ctx, "failed to upsert reaction",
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
			if err := s.notificationRepo.Upsert(ctx, tx, n); err != nil {
				slog.ErrorContext(ctx, "failed to create reaction notification",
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
		s.pusher.PushFrom(ctx, event.UserID, req.UserID, model.NotificationTypeReaction, event.ID)
	}
	return response, nil
}

func (s *reactionService) RemoveReaction(ctx context.Context, req *dto.RemoveReactionRequest) error {
	reactionType := model.ReactionType(req.Type)
	if reactionType != model.ReactionTypeLike && reactionType != model.ReactionTypeCheer {
		return errcode.BadRequest
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.reactionRepo.Delete(ctx, tx, req.EventID, req.UserID, reactionType); err != nil {
			slog.ErrorContext(ctx, "failed to delete reaction",
				"event_id", req.EventID,
				"user_id", req.UserID,
				"type", req.Type,
				"error", err,
			)
			return err
		}
		if err := s.notificationRepo.DeleteByActorAndEvent(ctx, tx, req.UserID, req.EventID, model.NotificationTypeReaction); err != nil {
			slog.ErrorContext(ctx, "failed to delete reaction notification",
				"event_id", req.EventID,
				"actor_id", req.UserID,
				"error", err,
			)
			return err
		}
		return nil
	})
}
