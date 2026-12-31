package handler

import (
	"context"
	"log/slog"
	"planet/internal/pkg"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// HealthPath는 배포 서비스가 부르는 주소라 API 키를 확인하지 않는다.
const HealthPath = "/health"

type SystemHandler interface {
	Health(c *gin.Context)
	GetConfig(c *gin.Context)
}

type systemHandler struct {
	db          *gorm.DB
	imageUpload bool
}

func NewSystemHandler(db *gorm.DB, imageUpload bool) SystemHandler {
	return &systemHandler{db: db, imageUpload: imageUpload}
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
		slog.Error("health check failed", "error", err)
		pkg.Fail(c, 503, "unavailable")
		return
	}
	pkg.Success(c, 200, gin.H{"status": "ok"})
}

// GetConfig는 화면이 서버 설정에 따라 달라져야 하는 것을 알려 준다.
func (h *systemHandler) GetConfig(c *gin.Context) {
	pkg.Success(c, 200, gin.H{"profile_image_upload": h.imageUpload})
}
