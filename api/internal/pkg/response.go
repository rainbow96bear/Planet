package pkg

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Success(c *gin.Context, status int, data interface{}) {
	c.JSON(status, data)
}

func Fail(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{
		"error": gin.H{"message": message},
	})
}

// FailInternal은 예상하지 못한 오류에 응답한다. DB 오류 같은 내부 내용은 로그에만 남기고
// 사용자에게는 보내지 않는다.
func FailInternal(c *gin.Context, err error) {
	slog.Error("request failed", "method", c.Request.Method, "path", c.FullPath(), "error", err)
	Fail(c, http.StatusInternalServerError, "요청을 처리하지 못했습니다. 잠시 후 다시 시도해 주세요.")
}
