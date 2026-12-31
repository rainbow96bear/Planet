package service

import (
	"log/slog"
	"planet/internal/dto"
	"planet/internal/model"
	"planet/internal/repository"

	"gorm.io/gorm"
)

type NotificationService interface {
	GetNotifications(receiverID string) ([]*dto.GetNotificationsResponse, error)
	GetUnreadCount(receiverID string) (*dto.GetUnreadCountResponse, error)
	MarkAllAsRead(receiverID string) error
}

type notificationService struct {
	db               *gorm.DB
	notificationRepo repository.NotificationRepository
	userRepo         repository.UserRepository
	eventRepo        repository.EventRepository
}

func NewNotificationService(
	db *gorm.DB,
	notificationRepo repository.NotificationRepository,
	userRepo repository.UserRepository,
	eventRepo repository.EventRepository,
) NotificationService {
	return &notificationService{
		db:               db,
		notificationRepo: notificationRepo,
		userRepo:         userRepo,
		eventRepo:        eventRepo,
	}
}

func (s *notificationService) GetNotifications(receiverID string) ([]*dto.GetNotificationsResponse, error) {
	notifications, err := s.notificationRepo.FindByReceiverID(receiverID)
	if err != nil {
		slog.Error("failed to fetch notifications", "receiver_id", receiverID, "error", err)
		return nil, err
	}

	result := make([]*dto.GetNotificationsResponse, 0, len(notifications))
	for _, n := range notifications {
		actor, err := s.userRepo.FindByUserId(n.ActorID)
		if err != nil {
			// actor 조회 실패는 알림 하나만 건너뛰고 전체 목록은 계속 반환한다.
			// 다만 원인 파악을 위해(탈퇴 유저인지, DB 문제인지) 흔적은 남긴다.
			slog.Warn("dropped notification: actor not found",
				"notification_id", n.ID,
				"actor_id", n.ActorID,
				"error", err,
			)
			continue
		}
		item := &dto.GetNotificationsResponse{
			ID:                n.ID,
			ActorID:           n.ActorID,
			ActorUsername:     actor.Username,
			ActorNickname:     actor.Nickname,
			ActorProfileImage: actor.ProfileImage,
			Type:              string(n.Type),
			IsRead:            n.IsRead,
			CreatedAt:         n.CreatedAt,
		}
		if n.TargetType == model.NotificationTargetTypeEvent {
			item.EventID = n.TargetID
		}
		// 내 일정에 대한 알림은 사람 대신 일정 제목을 보여준다.
		if n.Type == model.NotificationTypeEventReminder || n.Type == model.NotificationTypeEventHidden {
			event, err := s.eventRepo.GetEventByID(n.TargetID)
			if err != nil {
				slog.Warn("dropped notification: event not found", "notification_id", n.ID, "event_id", n.TargetID, "error", err)
				continue
			}
			item.EventTitle = event.Title
			if n.Type == model.NotificationTypeEventReminder {
				item.EventStartAt, item.EventEndAt = &event.StartAt, &event.EndAt
			}
		}
		result = append(result, item)
	}
	return result, nil
}

func (s *notificationService) GetUnreadCount(receiverID string) (*dto.GetUnreadCountResponse, error) {
	count, err := s.notificationRepo.CountUnread(receiverID)
	if err != nil {
		slog.Error("failed to count unread notifications", "receiver_id", receiverID, "error", err)
		return nil, err
	}
	return &dto.GetUnreadCountResponse{Count: count}, nil
}

func (s *notificationService) MarkAllAsRead(receiverID string) error {
	if err := s.notificationRepo.MarkAllAsRead(receiverID); err != nil {
		slog.Error("failed to mark notifications as read", "receiver_id", receiverID, "error", err)
		return err
	}
	return nil
}
