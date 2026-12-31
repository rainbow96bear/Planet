package handler

import (
	"errors"
	"planet/internal/dto"
	"planet/internal/pkg"
	"planet/internal/service"

	"github.com/gin-gonic/gin"
)

type NotificationHandler interface {
	GetNotifications(c *gin.Context)
	GetUnreadCount(c *gin.Context)
	MarkAllAsRead(c *gin.Context)
	GetSettings(c *gin.Context)
	UpdateSettings(c *gin.Context)
	SavePushSubscription(c *gin.Context)
	DeletePushSubscription(c *gin.Context)
}

type notificationHandler struct {
	notificationSvc service.NotificationService
	pushSvc         service.PushService
}

func NewNotificationHandler(notificationSvc service.NotificationService, pushSvc service.PushService) NotificationHandler {
	return &notificationHandler{notificationSvc: notificationSvc, pushSvc: pushSvc}
}

func (h *notificationHandler) GetNotifications(c *gin.Context) {
	userID := c.GetString("userID")

	page, ok := bindPage(c)
	if !ok {
		return
	}
	notifications, err := h.notificationSvc.GetNotifications(userID, page)
	if err != nil {
		pkg.Fail(c, 500, "알림을 불러오지 못했습니다")
		return
	}

	pkg.Success(c, 200, notifications)
}

func (h *notificationHandler) GetUnreadCount(c *gin.Context) {
	userID := c.GetString("userID")

	result, err := h.notificationSvc.GetUnreadCount(userID)
	if err != nil {
		pkg.Fail(c, 500, "알림 수를 불러오지 못했습니다")
		return
	}

	pkg.Success(c, 200, result)
}

func (h *notificationHandler) MarkAllAsRead(c *gin.Context) {
	userID := c.GetString("userID")

	if err := h.notificationSvc.MarkAllAsRead(userID); err != nil {
		pkg.Fail(c, 500, "읽음 처리에 실패했습니다")
		return
	}

	pkg.Success(c, 200, nil)
}

func (h *notificationHandler) GetSettings(c *gin.Context) {
	settings, err := h.pushSvc.GetSettings(c.GetString("userID"))
	if err != nil {
		pkg.Fail(c, 500, "알림 설정을 불러오지 못했습니다")
		return
	}
	pkg.Success(c, 200, settings)
}

func (h *notificationHandler) UpdateSettings(c *gin.Context) {
	var req dto.UpdateNotificationSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailBinding(c, err)
		return
	}
	if err := h.pushSvc.UpdateSettings(c.GetString("userID"), &req); err != nil {
		pkg.Fail(c, 500, "알림 설정을 저장하지 못했습니다")
		return
	}
	c.Status(204)
}

func (h *notificationHandler) SavePushSubscription(c *gin.Context) {
	var req dto.SavePushSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailBinding(c, err)
		return
	}
	err := h.pushSvc.Subscribe(c.GetString("userID"), &req)
	if errors.Is(err, service.ErrInvalidPushSubscription) {
		pkg.Fail(c, 400, err.Error())
		return
	}
	if err != nil {
		pkg.Fail(c, 500, "알림을 켜지 못했습니다")
		return
	}
	c.Status(204)
}

func (h *notificationHandler) DeletePushSubscription(c *gin.Context) {
	var req dto.DeletePushSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailBinding(c, err)
		return
	}
	if err := h.pushSvc.Unsubscribe(c.GetString("userID"), req.Endpoint); err != nil {
		pkg.Fail(c, 500, "알림을 끄지 못했습니다")
		return
	}
	c.Status(204)
}
