package service

import (
	"context"
	"log/slog"
	"planet/internal/model"
	"planet/internal/repository"
	"time"

	"gorm.io/gorm"
)

const (
	reminderInterval = 15 * time.Second
	reminderBatch    = 100
	// 서버가 꺼져 있던 동안 지나간 알림을 이만큼까지는 늦게라도 보낸다.
	reminderGrace = 10 * time.Minute
)

// ReminderService는 시작할 때가 된 일정을 찾아 작성자에게 알린다.
type ReminderService struct {
	db               *gorm.DB
	eventRepo        repository.EventRepository
	notificationRepo repository.NotificationRepository
	pusher           Pusher
}

func NewReminderService(db *gorm.DB, eventRepo repository.EventRepository, notificationRepo repository.NotificationRepository, pusher Pusher) *ReminderService {
	return &ReminderService{db: db, eventRepo: eventRepo, notificationRepo: notificationRepo, pusher: pusher}
}

// Run은 ctx가 끝날 때까지 주기적으로 확인한다.
func (s *ReminderService) Run(ctx context.Context) {
	ticker := time.NewTicker(reminderInterval)
	defer ticker.Stop()
	for {
		if err := s.SendDue(ctx, time.Now()); err != nil {
			slog.ErrorContext(ctx, "failed to send reminders", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// SendDue는 now까지 알릴 시각이 된 일정을 모두 처리한다.
func (s *ReminderService) SendDue(ctx context.Context, now time.Time) error {
	work := context.WithoutCancel(ctx) // 서버를 끄는 중이어도 시작한 묶음은 끝낸다
	for ctx.Err() == nil {
		var claimed int
		var due []*model.Event
		err := s.db.WithContext(work).Transaction(func(tx *gorm.DB) error {
			events, err := s.eventRepo.ClaimDueReminders(work, tx, now, reminderBatch)
			if err != nil {
				return err
			}
			claimed = len(events)
			for _, e := range events {
				if !stillUseful(e, now) {
					continue
				}
				// 시간을 바꿔 다시 알릴 때도 목록 맨 위에 새로 나타나도록 이전 알림을 지운다.
				if err := s.notificationRepo.DeleteByActorAndEvent(work, tx, e.UserID, e.ID, model.NotificationTypeEventReminder); err != nil {
					return err
				}
				if err := s.notificationRepo.Upsert(work, tx, &model.Notification{
					ReceiverID: e.UserID,
					ActorID:    e.UserID,
					TargetID:   e.ID,
					TargetType: model.NotificationTargetTypeEvent,
					Type:       model.NotificationTypeEventReminder,
				}); err != nil {
					return err
				}
				due = append(due, e)
			}
			return nil
		})
		if err != nil {
			return err
		}
		for _, e := range due {
			s.pusher.PushReminder(work, e, now)
		}
		if claimed < reminderBatch {
			return nil
		}
	}
	return nil
}

// 이미 완료했거나, 서버가 꺼져 있던 사이 시작까지 지난 일정은 알리지 않는다.
func stillUseful(e *model.Event, now time.Time) bool {
	if e.IsCompleted || e.RemindBefore == nil {
		return false
	}
	return now.Before(e.StartAt) || now.Sub(remindTime(e.StartAt, *e.RemindBefore)) <= reminderGrace
}

func remindTime(start time.Time, before int) time.Time {
	return start.Add(-time.Duration(before) * time.Minute)
}

// nextReminder는 앞으로 알릴 시각을 정한다. 알리지 않거나 이미 지났으면 nil이다.
func nextReminder(start time.Time, before *int, now time.Time) *time.Time {
	if before == nil {
		return nil
	}
	if at := remindTime(start, *before); at.After(now) {
		return &at
	}
	return nil
}
