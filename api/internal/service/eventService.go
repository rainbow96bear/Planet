package service

import (
	"context"
	"errors"
	"log/slog"
	"planet/internal/dto"
	"planet/internal/errcode"
	"planet/internal/model"
	"planet/internal/repository"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type EventService interface {
	CreateEvent(ctx context.Context, req *dto.CreateEventRequest) (*dto.CreateEventResponse, error)
	// GetEvent는 viewerID가 볼 수 있는 일정의 상세를 준다. 볼 수 없으면 ErrEventNotFound다.
	GetEvent(ctx context.Context, eventID, viewerID string) (*dto.EventDetailResponse, error)
	// CopyEvent는 다른 사람의 일정을 내 일정에 추가하고, 간다고 표시할지 정한다. 이미 추가했으면 참여 표시만 바꾼다.
	CopyEvent(ctx context.Context, req *dto.CopyEventRequest) error
	// RemoveCopy는 추가한 일정을 내 일정에서 뺀다. 이미 없으면 그대로 성공한다.
	RemoveCopy(ctx context.Context, eventID, userID string) error
	DeleteEvent(ctx context.Context, req *dto.DeleteEventRequest) error
	GetEventsByMonth(ctx context.Context, req *dto.GetEventsByMonthRequest) ([]*dto.GetEventsByMonthResponse, error)
	GetOrbitEventsByMonth(ctx context.Context, req *dto.GetOrbitEventsByMonthRequest) ([]*dto.OrbitEventResponse, error)
	UpdateEvent(ctx context.Context, req *dto.UpdateEventRequest) (*dto.UpdateEventResponse, error)
	// SetCompletion은 완료 여부를 지정한 값으로 맞춘다. 같은 요청을 여러 번 보내도 결과가 같다.
	SetCompletion(ctx context.Context, req *dto.SetCompletionRequest) error
}

type eventService struct {
	db               *gorm.DB
	eventRepo        repository.EventRepository
	feedRepo         repository.FeedRepository
	reactionRepo     repository.ReactionRepository
	notificationRepo repository.NotificationRepository
	pusher           Pusher
}

// 일정 화면에 보여주는 가는 사람의 최대 인원. 전체 인원은 따로 센다.
const goingListLimit = 50

func NewEventService(
	db *gorm.DB,
	eventRepo repository.EventRepository,
	feedRepo repository.FeedRepository,
	reactionRepo repository.ReactionRepository,
	notificationRepo repository.NotificationRepository,
	pusher Pusher,
) EventService {
	return &eventService{
		db:               db,
		eventRepo:        eventRepo,
		feedRepo:         feedRepo,
		reactionRepo:     reactionRepo,
		notificationRepo: notificationRepo,
		pusher:           pusher,
	}
}

func (s *eventService) CreateEvent(ctx context.Context, req *dto.CreateEventRequest) (*dto.CreateEventResponse, error) {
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
			Place:        req.Place,
			Link:         req.Link,
			StartAt:      start,
			EndAt:        start.Add(req.EndAt.Sub(req.StartAt)),
			Visibility:   req.Visibility,
			RemindBefore: req.RemindBefore,
			RemindAt:     nextReminder(start, req.RemindBefore, now),
		}
	}
	event := events[0]

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.eventRepo.CreateEvents(ctx, tx, events); err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return err // 이미 추가한 일정. CopyEvent가 처리한다
			}
			slog.ErrorContext(ctx, "failed to create event", "user_id", req.UserID, "error", err)
			return err
		}

		// 반복 일정이 피드를 채우지 않도록 첫 일정만 올린다.
		if err := s.feedRepo.Create(ctx, tx, &model.Feed{
			ActorID: req.UserID,
			EventID: event.ID,
			Type:    model.EventCreated,
		}); err != nil {
			slog.ErrorContext(ctx, "failed to create feed for event", "event_id", event.ID, "user_id", req.UserID, "error", err)
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	slog.InfoContext(ctx, "event created", "event_id", event.ID, "user_id", req.UserID, "visibility", event.Visibility, "count", len(events))

	return &dto.CreateEventResponse{
		ID:           event.ID,
		Title:        event.Title,
		Description:  event.Description,
		Place:        event.Place,
		Link:         event.Link,
		StartAt:      event.StartAt,
		EndAt:        event.EndAt,
		IsCompleted:  event.IsCompleted,
		Visibility:   event.Visibility,
		RemindBefore: event.RemindBefore,
		SeriesID:     event.SeriesID,
	}, nil
}

func (s *eventService) visibleEvent(ctx context.Context, eventID, viewerID string) (*model.Event, error) {
	// 주소에 적힌 값이라 uuid가 아닐 수 있다. 그대로 조회하면 DB 오류가 된다.
	if uuid.Validate(eventID) != nil {
		return nil, errcode.EventNotFound
	}
	event, err := s.eventRepo.GetVisibleEvent(ctx, eventID, viewerID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errcode.EventNotFound
	}
	if err != nil {
		slog.ErrorContext(ctx, "failed to fetch event", "event_id", eventID, "error", err)
		return nil, err
	}
	return event, nil
}

// ownEvent는 userID가 고칠 수 있는 자기 일정을 찾는다.
// 남의 일정이면, 볼 수 있을 때만 권한이 없다고 알리고 볼 수 없으면 없는 일정으로 답한다.
func (s *eventService) ownEvent(ctx context.Context, eventID, userID string) (*model.Event, error) {
	event, err := s.visibleEvent(ctx, eventID, userID)
	if err != nil {
		return nil, err
	}
	if event.UserID != userID {
		slog.WarnContext(ctx, "unauthorized event change attempt", "event_id", eventID, "owner_id", event.UserID, "requester_id", userID)
		return nil, errcode.NotEventOwner
	}
	return event, nil
}

func (s *eventService) GetEvent(ctx context.Context, eventID, viewerID string) (*dto.EventDetailResponse, error) {
	event, err := s.visibleEvent(ctx, eventID, viewerID)
	if err != nil {
		return nil, err
	}
	reactions, err := s.reactionRepo.Summarize(ctx, eventID, viewerID)
	if err != nil {
		slog.ErrorContext(ctx, "failed to summarize reactions", "event_id", eventID, "error", err)
		return nil, err
	}

	res := &dto.EventDetailResponse{
		GetEventsByMonthResponse: dto.GetEventsByMonthResponse{
			ID:          event.ID,
			Title:       event.Title,
			Description: event.Description,
			Place:       event.Place,
			Link:        event.Link,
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
		res.CopiedFromID, res.Canceled = event.CopiedFromID, event.CanceledAt != nil
	case viewerID != "":
		mine, err := s.eventRepo.FindCopy(ctx, viewerID, eventID)
		if err != nil {
			slog.ErrorContext(ctx, "failed to check copied event", "event_id", eventID, "user_id", viewerID, "error", err)
			return nil, err
		}
		res.IsCopied, res.IsGoing = mine != nil, mine != nil && mine.Going
	}

	if res.GoingCount, err = s.eventRepo.CountGoing(ctx, eventID); err == nil {
		res.GoingPeople, err = s.eventRepo.FindGoing(ctx, event, viewerID, goingListLimit)
	}
	if err != nil {
		slog.ErrorContext(ctx, "failed to fetch attendees", "event_id", eventID, "error", err)
		return nil, err
	}
	return res, nil
}

func (s *eventService) CopyEvent(ctx context.Context, req *dto.CopyEventRequest) error {
	event, err := s.visibleEvent(ctx, req.ID, req.UserID)
	if err != nil {
		return err
	}
	if event.UserID == req.UserID {
		return errcode.CopyOwnEvent
	}
	_, err = s.CreateEvent(ctx, &dto.CreateEventRequest{
		UserID:       req.UserID,
		Title:        event.Title,
		Description:  event.Description,
		Place:        event.Place,
		Link:         event.Link,
		StartAt:      event.StartAt,
		EndAt:        event.EndAt,
		Visibility:   model.VisibilityPrivate,
		RemindBefore: req.RemindBefore,
		CopiedFromID: &event.ID,
	})
	if err != nil && !errors.Is(err, gorm.ErrDuplicatedKey) { // 이미 추가했으면 참여 표시만 바꾼다
		return err
	}
	return s.setGoing(ctx, event, req.UserID, req.Going)
}

// setGoing은 참여 표시를 바꾸고, 바뀌었을 때만 일정을 올린 사람에게 알린다.
func (s *eventService) setGoing(ctx context.Context, event *model.Event, userID string, going bool) error {
	var changed bool
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) (err error) {
		if changed, err = s.eventRepo.SetGoing(ctx, tx, userID, event.ID, going); err != nil || !changed {
			return err
		}
		if !going {
			return s.notificationRepo.DeleteByActorAndEvent(ctx, tx, userID, event.ID, model.NotificationTypeEventGoing)
		}
		return s.notificationRepo.Upsert(ctx, tx, &model.Notification{
			ReceiverID: event.UserID, ActorID: userID,
			TargetID: event.ID, TargetType: model.NotificationTargetTypeEvent, Type: model.NotificationTypeEventGoing,
		})
	})
	if err != nil {
		slog.ErrorContext(ctx, "failed to set going", "event_id", event.ID, "user_id", userID, "going", going, "error", err)
		return err
	}
	if changed && going {
		s.pusher.PushFrom(ctx, event.UserID, userID, model.NotificationTypeEventGoing, event.ID)
	}
	return nil
}

func (s *eventService) RemoveCopy(ctx context.Context, eventID, userID string) error {
	mine, err := s.eventRepo.FindCopy(ctx, userID, eventID)
	if err != nil {
		slog.ErrorContext(ctx, "failed to find copied event", "event_id", eventID, "user_id", userID, "error", err)
		return err
	}
	if mine == nil {
		return nil
	}
	return s.DeleteEvent(ctx, &dto.DeleteEventRequest{ID: mine.ID, UserID: userID, Scope: dto.EventScopeThis})
}

// notice는 일정을 추가한 사람들에게 보낼, 한 일정의 변경이나 취소다.
type notice struct {
	event  *model.Event
	kind   model.NotificationType
	copies []repository.EventCopy
}

func (s *eventService) saveNotices(ctx context.Context, tx *gorm.DB, notices []notice) error {
	for _, n := range notices {
		list := make([]*model.Notification, len(n.copies))
		for i, c := range n.copies {
			list[i] = &model.Notification{
				ReceiverID: c.UserID, ActorID: n.event.UserID,
				TargetID: c.ID, TargetType: model.NotificationTargetTypeEvent, Type: n.kind,
			}
		}
		if err := s.notificationRepo.ReplaceAll(ctx, tx, list); err != nil {
			return err
		}
	}
	return nil
}

// pushNotices는 저장을 마친 뒤 푸시를 보낸다. 반복 일정을 한꺼번에 바꿔도 한 사람에게 한 번만 보낸다.
func (s *eventService) pushNotices(ctx context.Context, notices []notice) {
	sent := map[string]bool{}
	for _, n := range notices {
		var receivers []string
		for _, c := range n.copies {
			if !sent[c.UserID] {
				sent[c.UserID] = true
				receivers = append(receivers, c.UserID)
			}
		}
		if len(receivers) > 0 {
			s.pusher.PushEventNotice(ctx, receivers, n.event, n.kind, time.Now())
		}
	}
}

// targets는 고치거나 지울 일정을 찾는다. 반복 일정이 아니면 범위와 관계없이 그 일정 하나다.
func (s *eventService) targets(ctx context.Context, tx *gorm.DB, event *model.Event, scope dto.EventScope) ([]*model.Event, error) {
	if scope != dto.EventScopeFollowing || event.SeriesID == nil {
		return []*model.Event{event}, nil
	}
	return s.eventRepo.FindFollowing(ctx, tx, event)
}

func (s *eventService) DeleteEvent(ctx context.Context, req *dto.DeleteEventRequest) error {
	event, err := s.ownEvent(ctx, req.ID, req.UserID)
	if err != nil {
		return err
	}

	var ids []string
	var canceled []notice
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		events, err := s.targets(ctx, tx, event, req.Scope)
		if err != nil {
			return err
		}
		byID := map[string]*model.Event{}
		for _, e := range events {
			ids = append(ids, e.ID)
			byID[e.ID] = e
			if e.CopiedFromID != nil && e.Going {
				if err := s.notificationRepo.DeleteByActorAndEvent(ctx, tx, e.UserID, *e.CopiedFromID, model.NotificationTypeEventGoing); err != nil {
					return err
				}
			}
		}
		// 지우고 나면 누가 볼 수 있었는지 확인할 수 없으므로 먼저 알린다.
		copies, err := s.eventRepo.CancelCopies(ctx, tx, ids, time.Now())
		if err != nil {
			return err
		}
		bySource := map[string][]repository.EventCopy{}
		for _, c := range copies {
			bySource[c.SourceID] = append(bySource[c.SourceID], c)
		}
		for _, id := range ids { // 시간 순서를 지켜 가장 가까운 일정으로 푸시를 보낸다
			if list := bySource[id]; len(list) > 0 {
				canceled = append(canceled, notice{byID[id], model.NotificationTypeEventCanceled, list})
			}
		}
		if err := s.saveNotices(ctx, tx, canceled); err != nil {
			return err
		}
		for _, remove := range []func(context.Context, *gorm.DB, []string) error{
			s.eventRepo.DeleteEvents,
			s.feedRepo.DeleteByEventIDs,
			s.reactionRepo.DeleteByEventIDs,
			s.notificationRepo.DeleteByEventIDs,
		} {
			if err := remove(ctx, tx, ids); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		slog.ErrorContext(ctx, "failed to delete event", "event_id", req.ID, "user_id", req.UserID, "scope", req.Scope, "error", err)
		return err
	}

	s.pushNotices(ctx, canceled)
	slog.InfoContext(ctx, "event deleted", "event_id", req.ID, "user_id", req.UserID, "count", len(ids))
	return nil
}

func (s *eventService) GetEventsByMonth(ctx context.Context, req *dto.GetEventsByMonthRequest) ([]*dto.GetEventsByMonthResponse, error) {
	events, err := s.eventRepo.GetEventsByMonth(ctx, req.UserID, req.Year, req.Month, req.RequesterUserId)
	if err != nil {
		slog.ErrorContext(ctx, "failed to fetch events by month",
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
			Place:       event.Place,
			Link:        event.Link,
			StartAt:     event.StartAt,
			EndAt:       event.EndAt,
			IsCompleted: event.IsCompleted,
			Visibility:  event.Visibility,
		}
		if event.UserID == req.RequesterUserId {
			result[i].RemindBefore = event.RemindBefore
			result[i].SeriesID = event.SeriesID
			result[i].Hidden = event.HiddenAt != nil
			result[i].CopiedFromID = event.CopiedFromID
			result[i].Canceled = event.CanceledAt != nil
		}
	}
	return result, nil
}

func (s *eventService) GetOrbitEventsByMonth(ctx context.Context, req *dto.GetOrbitEventsByMonthRequest) ([]*dto.OrbitEventResponse, error) {
	events, err := s.eventRepo.GetOrbitEventsByMonth(ctx, req.OrbiterID, req.Year, req.Month)
	if err != nil {
		slog.ErrorContext(ctx, "failed to fetch orbit events",
			"orbiter_id", req.OrbiterID,
			"year", req.Year,
			"month", req.Month,
			"error", err,
		)
		return nil, err
	}
	return events, nil
}

func (s *eventService) UpdateEvent(ctx context.Context, req *dto.UpdateEventRequest) (*dto.UpdateEventResponse, error) {
	existing, err := s.ownEvent(ctx, req.ID, req.UserID)
	if err != nil {
		return nil, err
	}

	updated := *existing
	var changed []notice
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		events, err := s.targets(ctx, tx, existing, req.Scope)
		if err != nil {
			return err
		}
		now := time.Now()
		original := *existing // 아래에서 existing도 바뀐다
		for _, e := range events {
			before := *e
			applyChange(e, &original, req)
			e.RemindAt = nextReminder(e.StartAt, e.RemindBefore, now)
			if err := s.eventRepo.UpdateEvent(ctx, tx, e); err != nil {
				return err
			}
			if e.ID == existing.ID {
				updated = *e
			}
			if e.StartAt.Equal(before.StartAt) && e.EndAt.Equal(before.EndAt) && e.Place == before.Place {
				continue
			}
			copies, err := s.eventRepo.SyncCopies(ctx, tx, &before, e, now)
			if err != nil {
				return err
			}
			// 이미 끝난 일정의 기록을 고친 것은 알릴 필요가 없다.
			if len(copies) > 0 && (e.EndAt.After(now) || before.EndAt.After(now)) {
				changed = append(changed, notice{e, model.NotificationTypeEventChanged, copies})
			}
		}
		return s.saveNotices(ctx, tx, changed)
	})
	if err != nil {
		slog.ErrorContext(ctx, "failed to update event", "event_id", req.ID, "user_id", req.UserID, "scope", req.Scope, "error", err)
		return nil, err
	}

	s.pushNotices(ctx, changed)
	slog.InfoContext(ctx, "event updated", "event_id", req.ID, "user_id", req.UserID, "scope", req.Scope)

	return &dto.UpdateEventResponse{
		ID:           updated.ID,
		Title:        updated.Title,
		Description:  updated.Description,
		Place:        updated.Place,
		Link:         updated.Link,
		StartAt:      updated.StartAt,
		EndAt:        updated.EndAt,
		IsCompleted:  updated.IsCompleted,
		Visibility:   updated.Visibility,
		RemindBefore: updated.RemindBefore,
		SeriesID:     updated.SeriesID,
		Hidden:       updated.HiddenAt != nil,
		CopiedFromID: updated.CopiedFromID,
		Canceled:     updated.CanceledAt != nil,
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
	if req.Place != before.Place {
		e.Place = req.Place
	}
	if req.Link != before.Link {
		e.Link = req.Link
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

func (s *eventService) SetCompletion(ctx context.Context, req *dto.SetCompletionRequest) error {
	event, err := s.ownEvent(ctx, req.ID, req.UserID)
	if err != nil {
		return err
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		changed, err := s.eventRepo.SetCompletion(ctx, tx, req.ID, *req.IsCompleted)
		if err != nil || !changed {
			return err // 이미 같은 상태면 피드를 중복해서 만들지 않는다
		}
		if *req.IsCompleted {
			return s.feedRepo.Create(ctx, tx, &model.Feed{
				ActorID: event.UserID,
				EventID: event.ID,
				Type:    model.EventCompleted,
			})
		}
		return s.feedRepo.DeleteByActorAndEvent(ctx, tx, event.UserID, event.ID, model.EventCompleted)
	})
	if err != nil {
		slog.ErrorContext(ctx, "failed to set event completion", "event_id", req.ID, "error", err)
	}
	return err
}
