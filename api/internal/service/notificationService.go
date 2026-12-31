package service

import (
	"log/slog"
	"planet/internal/dto"
	"planet/internal/repository"
)

// 화면(web/src/lib/api)은 이보다 적게 오면 마지막으로 본다.
const notificationPageSize = 20

type NotificationService interface {
	GetNotifications(receiverID string, page dto.PageQuery) ([]*dto.GetNotificationsResponse, error)
	GetUnreadCount(receiverID string) (*dto.GetUnreadCountResponse, error)
	MarkAllAsRead(receiverID string) error
}

type notificationService struct {
	notificationRepo repository.NotificationRepository
}

func NewNotificationService(notificationRepo repository.NotificationRepository) NotificationService {
	return &notificationService{notificationRepo: notificationRepo}
}

func (s *notificationService) GetNotifications(receiverID string, page dto.PageQuery) ([]*dto.GetNotificationsResponse, error) {
	notifications, err := s.notificationRepo.FindList(receiverID, page, notificationPageSize)
	if err != nil {
		slog.Error("failed to fetch notifications", "receiver_id", receiverID, "error", err)
	}
	return notifications, err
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
