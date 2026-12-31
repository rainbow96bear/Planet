package service

import (
	"errors"
	"log/slog"
	"planet/internal/dto"
	"planet/internal/model"
	"planet/internal/repository"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type EventService interface {
	CreateEvent(*dto.CreateEventRequest) (*dto.CreateEventResponse, error)
	// GetEvent는 viewerID가 볼 수 있는 일정의 상세를 준다. 볼 수 없으면 ErrEventNotFound다.
	GetEvent(eventID, viewerID string) (*dto.EventDetailResponse, error)
	// CopyEvent는 다른 사람의 일정을 '나만 보기'로 내 일정에 추가한다. 이미 추가했으면 그대로 성공한다.
	CopyEvent(*dto.CopyEventRequest) error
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

	starts := []time.Time{req.StartAt}
	var seriesID *string
	if req.Repeat != nil {
		var err error
		if starts, err = occurrences(req.StartAt, req.Repeat); err != nil {
			return nil, err
		}
		id := uuid.NewString()
		seriesID = &id
	}

	now := time.Now()
	events := make([]*model.Event, len(starts))
	for i, start := range starts {
		events[i] = &model.Event{
			UserID:       req.UserID,
			SeriesID:     seriesID,
			CopiedFromID: req.CopiedFromID,
			Title:        req.Title,
			Description:  req.Description,
			StartAt:      start,
			EndAt:        start.Add(req.EndAt.Sub(req.StartAt)),
			Visibility:   req.Visibility,
			RemindBefore: req.RemindBefore,
			RemindAt:     nextReminder(start, req.RemindBefore, now),
		}
	}
	event := events[0]

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.eventRepo.CreateEvents(tx, events); err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return err // 이미 추가한 일정. CopyEvent가 처리한다
			}
			slog.Error("failed to create event", "user_id", req.UserID, "error", err)
			return err
		}

		// 반복 일정이 피드를 채우지 않도록 첫 일정만 올린다.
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

	slog.Info("event created", "event_id", event.ID, "user_id", req.UserID, "visibility", event.Visibility, "count", len(events))

	return &dto.CreateEventResponse{
		ID:           event.ID,
		Title:        event.Title,
		Description:  event.Description,
		StartAt:      event.StartAt,
		EndAt:        event.EndAt,
		IsCompleted:  event.IsCompleted,
		Visibility:   event.Visibility,
		RemindBefore: event.RemindBefore,
		SeriesID:     event.SeriesID,
	}, nil
}

var ErrCopyOwnEvent = errors.New("내 일정은 추가할 수 없습니다")

func (s *eventService) visibleEvent(eventID, viewerID string) (*model.Event, error) {
	// 주소에 적힌 값이라 uuid가 아닐 수 있다. 그대로 조회하면 DB 오류가 된다.
	if uuid.Validate(eventID) != nil {
		return nil, ErrEventNotFound
	}
	event, err := s.eventRepo.GetVisibleEvent(eventID, viewerID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrEventNotFound
	}
	if err != nil {
		slog.Error("failed to fetch event", "event_id", eventID, "error", err)
		return nil, err
	}
	return event, nil
}

func (s *eventService) GetEvent(eventID, viewerID string) (*dto.EventDetailResponse, error) {
	event, err := s.visibleEvent(eventID, viewerID)
	if err != nil {
		return nil, err
	}
	reactions, err := s.reactionRepo.Summarize(eventID, viewerID)
	if err != nil {
		slog.Error("failed to summarize reactions", "event_id", eventID, "error", err)
		return nil, err
	}

	res := &dto.EventDetailResponse{
		GetEventsByMonthResponse: dto.GetEventsByMonthResponse{
			ID:          event.ID,
			Title:       event.Title,
			Description: event.Description,
			StartAt:     event.StartAt,
			EndAt:       event.EndAt,
			IsCompleted: event.IsCompleted,
			Visibility:  event.Visibility,
		},
		OwnerID:           event.UserID,
		OwnerUsername:     event.User.Username,
		OwnerNickname:     event.User.Nickname,
		OwnerProfileImage: event.User.ProfileImage,
		IsOwner:           event.UserID == viewerID,
		LikeCount:         reactions.LikeCount,
		CheerCount:        reactions.CheerCount,
		IsLiked:           reactions.IsLiked,
		IsCheered:         reactions.IsCheered,
	}
	switch {
	case res.IsOwner:
		res.RemindBefore, res.SeriesID = event.RemindBefore, event.SeriesID
		res.Hidden, res.HiddenReason = event.HiddenAt != nil, event.HiddenReason
	case viewerID != "":
		if res.IsCopied, err = s.eventRepo.HasCopy(viewerID, eventID); err != nil {
			slog.Error("failed to check copied event", "event_id", eventID, "user_id", viewerID, "error", err)
			return nil, err
		}
	}
	return res, nil
}

func (s *eventService) CopyEvent(req *dto.CopyEventRequest) error {
	event, err := s.visibleEvent(req.ID, req.UserID)
	if err != nil {
		return err
	}
	if event.UserID == req.UserID {
		return ErrCopyOwnEvent
	}
	_, err = s.CreateEvent(&dto.CreateEventRequest{
		UserID:       req.UserID,
		Title:        event.Title,
		Description:  event.Description,
		StartAt:      event.StartAt,
		EndAt:        event.EndAt,
		Visibility:   model.VisibilityPrivate,
		RemindBefore: req.RemindBefore,
		CopiedFromID: &event.ID,
	})
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return nil
	}
	return err
}

// targets는 고치거나 지울 일정을 찾는다. 반복 일정이 아니면 범위와 관계없이 그 일정 하나다.
func (s *eventService) targets(tx *gorm.DB, event *model.Event, scope dto.EventScope) ([]*model.Event, error) {
	if scope != dto.EventScopeFollowing || event.SeriesID == nil {
		return []*model.Event{event}, nil
	}
	return s.eventRepo.FindFollowing(tx, event)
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

	var ids []string
	err = s.db.Transaction(func(tx *gorm.DB) error {
		events, err := s.targets(tx, event, req.Scope)
		if err != nil {
			return err
		}
		for _, e := range events {
			ids = append(ids, e.ID)
		}
		for _, remove := range []func(*gorm.DB, []string) error{
			s.eventRepo.DeleteEvents,
			s.feedRepo.DeleteByEventIDs,
			s.reactionRepo.DeleteByEventIDs,
			s.notificationRepo.DeleteByEventIDs,
		} {
			if err := remove(tx, ids); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		slog.Error("failed to delete event", "event_id", req.ID, "user_id", req.UserID, "scope", req.Scope, "error", err)
		return err
	}

	slog.Info("event deleted", "event_id", req.ID, "user_id", req.UserID, "count", len(ids))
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
			result[i].SeriesID = event.SeriesID
			result[i].Hidden = event.HiddenAt != nil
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

	updated := *existing
	err = s.db.Transaction(func(tx *gorm.DB) error {
		events, err := s.targets(tx, existing, req.Scope)
		if err != nil {
			return err
		}
		now := time.Now()
		for _, e := range events {
			applyChange(e, existing, req)
			e.RemindAt = nextReminder(e.StartAt, e.RemindBefore, now)
			if err := s.eventRepo.UpdateEvent(tx, e); err != nil {
				return err
			}
			if e.ID == existing.ID {
				updated = *e
			}
		}
		return nil
	})
	if err != nil {
		slog.Error("failed to update event", "event_id", req.ID, "user_id", req.UserID, "scope", req.Scope, "error", err)
		return nil, err
	}

	slog.Info("event updated", "event_id", req.ID, "user_id", req.UserID, "scope", req.Scope)

	return &dto.UpdateEventResponse{
		ID:           updated.ID,
		Title:        updated.Title,
		Description:  updated.Description,
		StartAt:      updated.StartAt,
		EndAt:        updated.EndAt,
		IsCompleted:  updated.IsCompleted,
		Visibility:   updated.Visibility,
		RemindBefore: updated.RemindBefore,
		SeriesID:     updated.SeriesID,
		Hidden:       updated.HiddenAt != nil,
	}, nil
}

// applyChange는 사용자가 edited에서 바꾼 항목만 e에 옮긴다.
// 반복 일정 중 하나만 따로 고쳐 둔 내용이, 다른 항목을 한꺼번에 고칠 때 덮어써지지 않게 한다.
func applyChange(e, edited *model.Event, req *dto.UpdateEventRequest) {
	before := *edited // e와 edited가 같은 일정일 수 있다
	if req.Title != before.Title {
		e.Title = req.Title
	}
	if req.Description != before.Description {
		e.Description = req.Description
	}
	if req.Visibility != before.Visibility {
		e.Visibility = req.Visibility
	}
	if !equalInt(req.RemindBefore, before.RemindBefore) {
		e.RemindBefore = req.RemindBefore
	}
	if !req.StartAt.Equal(before.StartAt) || !req.EndAt.Equal(before.EndAt) {
		e.StartAt = e.StartAt.Add(req.StartAt.Sub(before.StartAt))
		e.EndAt = e.StartAt.Add(req.EndAt.Sub(req.StartAt))
	}
}

func equalInt(a, b *int) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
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
