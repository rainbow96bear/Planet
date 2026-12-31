package service

import (
	"context"
	"log/slog"
	"planet/internal/dto"
	"planet/internal/repository"
)

// 화면(web/src/lib/api)은 이보다 적게 오면 마지막으로 본다.
const notificationPageSize = 20

type NotificationService interface {
	GetNotifications(ctx context.Context, receiverID string, page dto.PageQuery) ([]*dto.GetNotificationsResponse, error)
	GetUnreadCount(ctx context.Context, receiverID string) (*dto.GetUnreadCountResponse, error)
	MarkAllAsRead(ctx context.Context, receiverID string) error
}

type notificationService struct {
	notificationRepo repository.NotificationRepository
}

func NewNotificationService(notificationRepo repository.NotificationRepository) NotificationService {
	return &notificationService{notificationRepo: notificationRepo}
}

func (s *notificationService) GetNotifications(ctx context.Context, receiverID string, page dto.PageQuery) ([]*dto.GetNotificationsResponse, error) {
	notifications, err := s.notificationRepo.FindList(ctx, receiverID, page, notificationPageSize)
	if err != nil {
		slog.ErrorContext(ctx, "failed to fetch notifications", "receiver_id", receiverID, "error", err)
	}
	return notifications, err
}

func (s *notificationService) GetUnreadCount(ctx context.Context, receiverID string) (*dto.GetUnreadCountResponse, error) {
	count, err := s.notificationRepo.CountUnread(ctx, receiverID)
	if err != nil {
		slog.ErrorContext(ctx, "failed to count unread notifications", "receiver_id", receiverID, "error", err)
		return nil, err
	}
	return &dto.GetUnreadCountResponse{Count: count}, nil
}

func (s *notificationService) MarkAllAsRead(ctx context.Context, receiverID string) error {
	if err := s.notificationRepo.MarkAllAsRead(ctx, receiverID); err != nil {
		slog.ErrorContext(ctx, "failed to mark notifications as read", "receiver_id", receiverID, "error", err)
		return err
	}
	return nil
}
