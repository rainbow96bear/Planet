package handler

import (
	"errors"
	"planet/internal/dto"
	"planet/internal/pkg"
	"planet/internal/service"

	"github.com/gin-gonic/gin"
)

// SafetyHandler는 차단과 신고를 처리한다.
type SafetyHandler interface {
	Block(c *gin.Context)
	Unblock(c *gin.Context)
	GetBlocked(c *gin.Context)
	CreateReport(c *gin.Context)
}

type safetyHandler struct {
	blockSvc  service.BlockService
	reportSvc service.ReportService
}

func NewSafetyHandler(blockSvc service.BlockService, reportSvc service.ReportService) SafetyHandler {
	return &safetyHandler{blockSvc: blockSvc, reportSvc: reportSvc}
}

func (h *safetyHandler) Block(c *gin.Context) {
	err := h.blockSvc.Block(c.GetString("userID"), c.Param("userid"))
	switch {
	case errors.Is(err, service.ErrSelfBlock):
		pkg.Fail(c, 400, err.Error())
	case errors.Is(err, service.ErrUserNotFound):
		pkg.Fail(c, 404, err.Error())
	case err != nil:
		pkg.Fail(c, 500, "차단하지 못했습니다")
	default:
		c.Status(204)
	}
}

func (h *safetyHandler) Unblock(c *gin.Context) {
	if err := h.blockSvc.Unblock(c.GetString("userID"), c.Param("userid")); err != nil {
		pkg.Fail(c, 500, "차단을 해제하지 못했습니다")
		return
	}
	c.Status(204)
}

func (h *safetyHandler) GetBlocked(c *gin.Context) {
	users, err := h.blockSvc.GetBlocked(c.GetString("userID"))
	if err != nil {
		pkg.Fail(c, 500, "목록을 불러오지 못했습니다")
		return
	}
	pkg.Success(c, 200, users)
}

func (h *safetyHandler) CreateReport(c *gin.Context) {
	var req dto.CreateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.Fail(c, 400, "신고 내용을 확인해 주세요")
		return
	}
	req.ReporterID = c.GetString("userID")

	err := h.reportSvc.Create(&req)
	switch {
	case errors.Is(err, service.ErrSelfReport):
		pkg.Fail(c, 400, err.Error())
	case errors.Is(err, service.ErrUserNotFound), errors.Is(err, service.ErrEventNotFound):
		pkg.Fail(c, 404, err.Error())
	case errors.Is(err, service.ErrTooManyReports):
		pkg.Fail(c, 429, err.Error())
	case err != nil:
		pkg.Fail(c, 500, "신고를 보내지 못했습니다")
	default:
		c.Status(204)
	}
}
