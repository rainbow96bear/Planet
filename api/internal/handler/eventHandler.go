package handler

import (
	"errors"
	"planet/internal/dto"
	"planet/internal/pkg"
	"planet/internal/service"

	"github.com/gin-gonic/gin"
)

type EventHandler interface {
	CreateEvent(c *gin.Context)
	GetEvent(c *gin.Context)
	CopyEvent(c *gin.Context)
	DeleteEvent(c *gin.Context)
	UpdateEvent(c *gin.Context)
	GetEventsByMonth(c *gin.Context)
	GetOrbitEventsByMonth(c *gin.Context)
	SetCompletion(c *gin.Context)
}

type eventHandler struct {
	eventSvc service.EventService
}

func NewEventHandler(eventSvc service.EventService) EventHandler {
	return &eventHandler{
		eventSvc: eventSvc,
	}
}

func (h *eventHandler) CreateEvent(c *gin.Context) {
	var req dto.CreateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.Fail(c, 400, err.Error())
		return
	}

	req.UserID = c.GetString("userID")

	event, err := h.eventSvc.CreateEvent(&req)
	if errors.Is(err, service.ErrRepeatTooLong) || errors.Is(err, service.ErrRepeatEmpty) {
		pkg.Fail(c, 400, err.Error())
		return
	}
	if err != nil {
		pkg.FailInternal(c, err)
		return
	}
	pkg.Success(c, 201, event)
}

func (h *eventHandler) GetEvent(c *gin.Context) {
	event, err := h.eventSvc.GetEvent(c.Param("event_id"), c.GetString("userID"))
	if errors.Is(err, service.ErrEventNotFound) {
		pkg.Fail(c, 404, err.Error())
		return
	}
	if err != nil {
		pkg.Fail(c, 500, "일정을 불러오지 못했습니다")
		return
	}
	pkg.Success(c, 200, event)
}

func (h *eventHandler) CopyEvent(c *gin.Context) {
	var req dto.CopyEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.Fail(c, 400, err.Error())
		return
	}
	req.ID = c.Param("event_id")
	req.UserID = c.GetString("userID")

	err := h.eventSvc.CopyEvent(&req)
	switch {
	case errors.Is(err, service.ErrEventNotFound):
		pkg.Fail(c, 404, err.Error())
	case errors.Is(err, service.ErrCopyOwnEvent):
		pkg.Fail(c, 400, err.Error())
	case err != nil:
		pkg.Fail(c, 500, "일정을 추가하지 못했습니다")
	default:
		c.Status(204)
	}
}

func (h *eventHandler) DeleteEvent(c *gin.Context) {
	var query dto.EventScopeQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		pkg.Fail(c, 400, err.Error())
		return
	}

	req := dto.DeleteEventRequest{
		ID:     c.Param("event_id"),
		UserID: c.GetString("userID"),
		Scope:  query.Scope,
	}

	if err := h.eventSvc.DeleteEvent(&req); err != nil {
		failEventChange(c, err)
		return
	}
	pkg.Success(c, 204, nil)
}

func (h *eventHandler) GetEventsByMonth(c *gin.Context) {
	userID := c.Param("userid")

	var req dto.GetEventsByMonthRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		pkg.Fail(c, 400, err.Error())
		return
	}

	req.UserID = userID
	req.RequesterUserId = c.GetString("userID")

	events, err := h.eventSvc.GetEventsByMonth(&req)
	if err != nil {
		pkg.FailInternal(c, err)
		return
	}

	if events == nil {
		events = []*dto.GetEventsByMonthResponse{} // null 대신 빈 배열
	}

	pkg.Success(c, 200, events)
}

// GetOrbitEventsByMonth는 내가 Orbit한 사람들의 일정을 조회한다.
// 대상은 항상 토큰의 사용자이므로 다른 사람의 Orbit 관계는 볼 수 없다.
func (h *eventHandler) GetOrbitEventsByMonth(c *gin.Context) {
	var req dto.GetOrbitEventsByMonthRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		pkg.Fail(c, 400, err.Error())
		return
	}
	req.OrbiterID = c.GetString("userID")

	events, err := h.eventSvc.GetOrbitEventsByMonth(&req)
	if err != nil {
		pkg.FailInternal(c, err)
		return
	}

	if events == nil {
		events = []*dto.OrbitEventResponse{}
	}

	pkg.Success(c, 200, events)
}

func (h *eventHandler) UpdateEvent(c *gin.Context) {
	var query dto.EventScopeQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		pkg.Fail(c, 400, err.Error())
		return
	}

	var req dto.UpdateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.Fail(c, 400, err.Error())
		return
	}
	req.ID = c.Param("event_id")
	req.UserID = c.GetString("userID")
	req.Scope = query.Scope

	event, err := h.eventSvc.UpdateEvent(&req)
	if err != nil {
		failEventChange(c, err)
		return
	}

	pkg.Success(c, 200, event)
}

func (h *eventHandler) SetCompletion(c *gin.Context) {
	var req dto.SetCompletionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.Fail(c, 400, err.Error())
		return
	}
	req.ID = c.Param("event_id")
	req.UserID = c.GetString("userID")

	if err := h.eventSvc.SetCompletion(&req); err != nil {
		failEventChange(c, err)
		return
	}
	c.Status(204)
}

func failEventChange(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrEventNotFound):
		pkg.Fail(c, 404, err.Error())
	case errors.Is(err, service.ErrNotEventOwner):
		pkg.Fail(c, 403, err.Error())
	default:
		pkg.FailInternal(c, err)
	}
}
