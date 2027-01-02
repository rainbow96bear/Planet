package handler

import (
	"context"
	"log/slog"
	"net/http"
	"planet/internal/dto"
	"planet/internal/errcode"
	"planet/internal/pkg"
	"planet/internal/trace"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// HealthPath는 배포 서비스가 부르는 주소라 API 키를 확인하지 않는다.
const HealthPath = "/health"

type SystemHandler interface {
	Health(c *gin.Context)
	GetConfig(c *gin.Context)
	ReportClientError(c *gin.Context)
}

type systemHandler struct {
	db           *gorm.DB
	imageUpload  bool
	testAccounts []dto.TestAccount
	clientErrors *pkg.Attempts
}

// 누구나 보낼 수 있으므로 서버 전체에서 10분에 이만큼만 남긴다. 로그 비용이 끝없이 늘지 않는다.
const maxClientErrors = 200

// testAccounts는 로컬에서만 넘긴다. 로그인 화면에 그대로 보인다.
func NewSystemHandler(db *gorm.DB, imageUpload bool, testAccounts []dto.TestAccount) SystemHandler {
	return &systemHandler{db: db, imageUpload: imageUpload, testAccounts: testAccounts, clientErrors: pkg.NewAttempts(maxClientErrors, 10*time.Minute)}
}

// Health는 요청을 처리할 수 있는 상태인지 DB 연결까지 확인한다.
func (h *systemHandler) Health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	conn, err := h.db.DB()
	if err == nil {
		err = conn.PingContext(ctx)
	}
	if err != nil {
		pkg.FailErr(c, err, errcode.DatabaseDown)
		return
	}
	pkg.Success(c, 200, gin.H{"status": "ok"})
}

// GetConfig는 화면이 서버 설정에 따라 달라져야 하는 것을 알려 준다.
func (h *systemHandler) GetConfig(c *gin.Context) {
	res := gin.H{"profile_image_upload": h.imageUpload}
	if len(h.testAccounts) > 0 {
		res["test_accounts"] = h.testAccounts
	}
	pkg.Success(c, 200, res)
}

// ReportClientError는 브라우저에서 난 오류를 우리 로그에 남긴다.
// 받은 값은 믿을 수 없으므로 길이를 제한하고, 로그에만 쓴다.
func (h *systemHandler) ReportClientError(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxClientErrorBody)
	var req dto.ClientErrorRequest
	if err := c.ShouldBindJSON(&req); err != nil || !trace.ValidID(req.RequestID) {
		pkg.Fail(c, errcode.BadRequest)
		return
	}
	if h.clientErrors.Take("all") {
		// 화면에 보인 번호로 찾을 수 있게, 이 요청의 번호 대신 그 번호로 남긴다.
		slog.ErrorContext(trace.With(c.Request.Context(), trace.New(req.RequestID)), "browser error",
			"code", req.Code,
			"error", req.Message,
			"stack", req.Stack,
			"page", req.Page,
			"version", req.Version,
			"browser", req.Browser,
			"user_id", c.GetString("userID"),
		)
	}
	c.Status(204)
}

const maxClientErrorBody = 32 << 10
