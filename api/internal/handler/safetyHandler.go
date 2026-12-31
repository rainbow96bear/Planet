package handler

import (
	"planet/internal/dto"
	"planet/internal/errcode"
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
	err := h.blockSvc.Block(c.Request.Context(), c.GetString("userID"), c.Param("userid"))
	if err != nil {
		pkg.FailErr(c, err, errcode.BlockFailed)
		return
	}
	c.Status(204)
}

func (h *safetyHandler) Unblock(c *gin.Context) {
	if err := h.blockSvc.Unblock(c.Request.Context(), c.GetString("userID"), c.Param("userid")); err != nil {
		pkg.FailErr(c, err, errcode.UnblockFailed)
		return
	}
	c.Status(204)
}

func (h *safetyHandler) GetBlocked(c *gin.Context) {
	users, err := h.blockSvc.GetBlocked(c.Request.Context(), c.GetString("userID"))
	if err != nil {
		pkg.FailErr(c, err, errcode.BlockListFailed)
		return
	}
	pkg.Success(c, 200, users)
}

func (h *safetyHandler) CreateReport(c *gin.Context) {
	var req dto.CreateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailBinding(c, err)
		return
	}
	req.ReporterID = c.GetString("userID")

	err := h.reportSvc.Create(c.Request.Context(), &req)
	if err != nil {
		pkg.FailErr(c, err, errcode.ReportFailed)
		return
	}
	c.Status(204)
}
