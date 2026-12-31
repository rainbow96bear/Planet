package handler

import (
	"planet/internal/errcode"
	"planet/internal/pkg"
	"planet/internal/service"

	"github.com/gin-gonic/gin"
)

type FeedHandler interface {
	GetFeed(c *gin.Context)
	GetExploreFeed(c *gin.Context)
}

type feedHandler struct {
	feedSvc service.FeedService
}

func NewFeedHandler(feedSvc service.FeedService) FeedHandler {
	return &feedHandler{feedSvc: feedSvc}
}

func (h *feedHandler) GetFeed(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		// 비로그인이면 explore로
		h.GetExploreFeed(c)
		return
	}
	page, ok := bindPage(c)
	if !ok {
		return
	}
	feed, err := h.feedSvc.GetFeed(c.Request.Context(), userID, page)
	if err != nil {
		pkg.FailErr(c, err, errcode.FeedLoadFailed)
		return
	}
	pkg.Success(c, 200, feed)
}

func (h *feedHandler) GetExploreFeed(c *gin.Context) {
	page, ok := bindPage(c)
	if !ok {
		return
	}
	// 비로그인이면 userID가 빈 문자열이며, 공개 피드를 반응 여부 없이 조회한다.
	feed, err := h.feedSvc.GetExploreFeed(c.Request.Context(), c.GetString("userID"), page)
	if err != nil {
		pkg.FailErr(c, err, errcode.ExploreLoadFailed)
		return
	}

	pkg.Success(c, 200, feed)
}
