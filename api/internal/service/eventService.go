package service

import (
	"errors"
	"log/slog"
	"planet/internal/dto"
	"planet/internal/model"
	"planet/internal/repository"
	"time"

	"gorm.io/gorm"
)

type EventService interface {
	CreateEvent(*dto.CreateEventRequest) (*dto.CreateEventResponse, error)
	DeleteEvent(*dto.DeleteEventRequest) error
	GetEventsByMonth(*dto.GetEventsByMonthRequest) ([]*dto.GetEventsByMonthResponse, error)
	GetOrbitEventsByMonth(req *dto.GetOrbitEventsByMonthRequest) ([]*dto.OrbitEventResponse, error)
	UpdateEvent(req *dto.UpdateEventRequest) (*dto.UpdateEventResponse, error)
	// SetCompletion은 완료 여부를 지정한 값으로 맞춘다. 같은 요청을 여러 번 보내도 결과가 같다.
	SetCompletion(*dto.SetCompletionRequest) error
}

type eventService struct {
	db               *gorm.DB
	eventRepo        repository.EventRepository
	feedRepo         repository.FeedRepository
	reactionRepo     repository.ReactionRepository
	notificationRepo repository.NotificationRepository
}

func NewEventService(
	db *gorm.DB,
	eventRepo repository.EventRepository,
	feedRepo repository.FeedRepository,
	reactionRepo repository.ReactionRepository,
	notificationRepo repository.NotificationRepository,
) EventService {
	return &eventService{
		db:               db,
		eventRepo:        eventRepo,
		feedRepo:         feedRepo,
		reactionRepo:     reactionRepo,
		notificationRepo: notificationRepo,
	}
}

func (s *eventService) CreateEvent(req *dto.CreateEventRequest) (*dto.CreateEventResponse, error) {
	// 공개 범위를 지정하지 않은 요청은 가장 좁은 범위로 저장한다.
	if req.Visibility == "" {
		req.Visibility = model.VisibilityPrivate
	}

	event := &model.Event{
		UserID:       req.UserID,
		Title:        req.Title,
		Description:  req.Description,
		StartAt:      req.StartAt,
		EndAt:        req.EndAt,
		Visibility:   req.Visibility,
		RemindBefore: req.RemindBefore,
		RemindAt:     nextReminder(req.StartAt, req.RemindBefore, time.Now()),
	}

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.eventRepo.CreateEvent(tx, event); err != nil {
			slog.Error("failed to create event", "user_id", req.UserID, "error", err)
			return err
		}

		// TargetID/TargetType → EventID, UserID → ActorID
		if err := s.feedRepo.Create(tx, &model.Feed{
			ActorID: req.UserID,
			EventID: event.ID,
			Type:    model.EventCreated,
		}); err != nil {
			slog.Error("failed to create feed for event", "event_id", event.ID, "user_id", req.UserID, "error", err)
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	slog.Info("event created", "event_id", event.ID, "user_id", req.UserID, "visibility", event.Visibility)

	return &dto.CreateEventResponse{
		ID:           event.ID,
		Title:        event.Title,
		Description:  event.Description,
		StartAt:      event.StartAt,
		EndAt:        event.EndAt,
		IsCompleted:  event.IsCompleted,
		Visibility:   event.Visibility,
		RemindBefore: event.RemindBefore,
	}, nil
}

func (s *eventService) DeleteEvent(req *dto.DeleteEventRequest) error {
	event, err := s.eventRepo.GetEventByID(req.ID)
	if err != nil {
		return errors.New("존재하지 않는 일정입니다")
	}
	if event.UserID != req.UserID {
		slog.Warn("unauthorized event delete attempt",
			"event_id", req.ID,
			"owner_id", event.UserID,
			"requester_id", req.UserID,
		)
		return errors.New("권한이 없습니다")
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.eventRepo.DeleteEvent(tx, req.ID); err != nil {
			slog.Error("failed to delete event", "event_id", req.ID, "user_id", req.UserID, "error", err)
			return err
		}

		if err := s.feedRepo.DeleteByEventID(tx, req.ID); err != nil {
			slog.Error("failed to delete feed for event", "event_id", req.ID, "error", err)
			return err
		}

		if err := s.reactionRepo.DeleteByEventID(tx, req.ID); err != nil {
			slog.Error("failed to delete reactions for event", "event_id", req.ID, "error", err)
			return err
		}

		if err := s.notificationRepo.DeleteByEvent(tx, req.ID); err != nil {
			slog.Error("failed to delete notifications for event", "event_id", req.ID, "error", err)
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	slog.Info("event deleted", "event_id", req.ID, "user_id", req.UserID)
	return nil
}

func (s *eventService) GetEventsByMonth(req *dto.GetEventsByMonthRequest) ([]*dto.GetEventsByMonthResponse, error) {
	events, err := s.eventRepo.GetEventsByMonth(req.UserID, req.Year, req.Month, req.RequesterUserId)
	if err != nil {
		slog.Error("failed to fetch events by month",
			"user_id", req.UserID,
			"year", req.Year,
			"month", req.Month,
			"error", err,
		)
		return nil, err
	}

	result := make([]*dto.GetEventsByMonthResponse, len(events))
	for i, event := range events {
		result[i] = &dto.GetEventsByMonthResponse{
			ID:          event.ID,
			Title:       event.Title,
			Description: event.Description,
			StartAt:     event.StartAt,
			EndAt:       event.EndAt,
			IsCompleted: event.IsCompleted,
			Visibility:  event.Visibility,
		}
		if event.UserID == req.RequesterUserId {
			result[i].RemindBefore = event.RemindBefore
		}
	}
	return result, nil
}

func (s *eventService) GetOrbitEventsByMonth(req *dto.GetOrbitEventsByMonthRequest) ([]*dto.OrbitEventResponse, error) {
	events, err := s.eventRepo.GetOrbitEventsByMonth(req.OrbiterID, req.Year, req.Month)
	if err != nil {
		slog.Error("failed to fetch orbit events",
			"orbiter_id", req.OrbiterID,
			"year", req.Year,
			"month", req.Month,
			"error", err,
		)
		return nil, err
	}
	return events, nil
}

func (s *eventService) UpdateEvent(req *dto.UpdateEventRequest) (*dto.UpdateEventResponse, error) {
	existing, err := s.eventRepo.GetEventByID(req.ID)
	if err != nil {
		return nil, errors.New("존재하지 않는 일정입니다")
	}
	if existing.UserID != req.UserID {
		slog.Warn("unauthorized event update attempt",
			"event_id", req.ID,
			"owner_id", existing.UserID,
			"requester_id", req.UserID,
		)
		return nil, errors.New("권한이 없습니다")
	}

	updated := &model.Event{
		BaseModel:    existing.BaseModel,
		Title:        req.Title,
		Description:  req.Description,
		StartAt:      req.StartAt,
		EndAt:        req.EndAt,
		Visibility:   req.Visibility,
		RemindBefore: req.RemindBefore,
		RemindAt:     nextReminder(req.StartAt, req.RemindBefore, time.Now()),
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.eventRepo.UpdateEvent(tx, updated); err != nil {
			slog.Error("failed to update event", "event_id", req.ID, "user_id", req.UserID, "error", err)
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	slog.Info("event updated", "event_id", req.ID, "user_id", req.UserID)

	return &dto.UpdateEventResponse{
		ID:           existing.ID,
		Title:        updated.Title,
		Description:  updated.Description,
		StartAt:      updated.StartAt,
		EndAt:        updated.EndAt,
		IsCompleted:  existing.IsCompleted,
		Visibility:   updated.Visibility,
		RemindBefore: updated.RemindBefore,
	}, nil
}

func (s *eventService) SetCompletion(req *dto.SetCompletionRequest) error {
	event, err := s.eventRepo.GetEventByID(req.ID)
	if err != nil {
		return errors.New("존재하지 않는 일정입니다")
	}
	if event.UserID != req.UserID {
		slog.Warn("unauthorized event completion attempt",
			"event_id", req.ID,
			"owner_id", event.UserID,
			"requester_id", req.UserID,
		)
		return errors.New("권한이 없습니다")
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		changed, err := s.eventRepo.SetCompletion(tx, req.ID, *req.IsCompleted)
		if err != nil || !changed {
			return err // 이미 같은 상태면 피드를 중복해서 만들지 않는다
		}
		if *req.IsCompleted {
			return s.feedRepo.Create(tx, &model.Feed{
				ActorID: event.UserID,
				EventID: event.ID,
				Type:    model.EventCompleted,
			})
		}
		return s.feedRepo.DeleteByActorAndEvent(tx, event.UserID, event.ID, model.EventCompleted)
	})
	if err != nil {
		slog.Error("failed to set event completion", "event_id", req.ID, "error", err)
	}
	return err
}
