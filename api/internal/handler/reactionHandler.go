package handler

import (
	"planet/internal/dto"
	"planet/internal/errcode"
	"planet/internal/pkg"
	"planet/internal/service"

	"github.com/gin-gonic/gin"
)

type ReactionHandler interface {
	AddReaction(c *gin.Context)
	RemoveReaction(c *gin.Context)
}

type reactionHandler struct {
	reactionSvc service.ReactionService
}

func NewReactionHandler(reactionSvc service.ReactionService) ReactionHandler {
	return &reactionHandler{
		reactionSvc: reactionSvc,
	}
}

func (h *reactionHandler) AddReaction(c *gin.Context) {
	var req dto.AddReactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailBinding(c, err)
		return
	}

	req.EventID = c.Param("event_id")
	req.UserID = c.GetString("userID")

	reaction, err := h.reactionSvc.AddReaction(c.Request.Context(), &req)
	if err != nil {
		pkg.FailErr(c, err, errcode.ReactionFailed)
		return
	}

	pkg.Success(c, 201, reaction)
}

func (h *reactionHandler) RemoveReaction(c *gin.Context) {
	var req dto.RemoveReactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailBinding(c, err)
		return
	}

	req.EventID = c.Param("event_id")
	req.UserID = c.GetString("userID")

	if err := h.reactionSvc.RemoveReaction(c.Request.Context(), &req); err != nil {
		pkg.FailErr(c, err, errcode.ReactionRemoveFailed)
		return
	}

	pkg.Success(c, 204, nil)
}
