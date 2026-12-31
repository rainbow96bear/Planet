package handler

import (
	"planet/internal/dto"
	"planet/internal/errcode"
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
	notifications, err := h.notificationSvc.GetNotifications(c.Request.Context(), userID, page)
	if err != nil {
		pkg.FailErr(c, err, errcode.NotiListFailed)
		return
	}

	pkg.Success(c, 200, notifications)
}

func (h *notificationHandler) GetUnreadCount(c *gin.Context) {
	userID := c.GetString("userID")

	result, err := h.notificationSvc.GetUnreadCount(c.Request.Context(), userID)
	if err != nil {
		pkg.FailErr(c, err, errcode.NotiCountFailed)
		return
	}

	pkg.Success(c, 200, result)
}

func (h *notificationHandler) MarkAllAsRead(c *gin.Context) {
	userID := c.GetString("userID")

	if err := h.notificationSvc.MarkAllAsRead(c.Request.Context(), userID); err != nil {
		pkg.FailErr(c, err, errcode.NotiReadFailed)
		return
	}

	pkg.Success(c, 200, nil)
}

func (h *notificationHandler) GetSettings(c *gin.Context) {
	settings, err := h.pushSvc.GetSettings(c.Request.Context(), c.GetString("userID"))
	if err != nil {
		pkg.FailErr(c, err, errcode.NotiSettingsLoadFailed)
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
	if err := h.pushSvc.UpdateSettings(c.Request.Context(), c.GetString("userID"), &req); err != nil {
		pkg.FailErr(c, err, errcode.NotiSettingsSaveFailed)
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
	err := h.pushSvc.Subscribe(c.Request.Context(), c.GetString("userID"), &req)
	if err != nil {
		pkg.FailErr(c, err, errcode.PushOnFailed)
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
	if err := h.pushSvc.Unsubscribe(c.Request.Context(), c.GetString("userID"), req.Endpoint); err != nil {
		pkg.FailErr(c, err, errcode.PushOffFailed)
		return
	}
	c.Status(204)
}
