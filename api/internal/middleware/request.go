package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"planet/internal/errcode"
	"planet/internal/pkg"
	"planet/internal/trace"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
)

// 이보다 오래 걸린 요청은 성공했더라도 경고로 남긴다.
const slowRequest = time.Second

// 몇 초마다 오는 확인 요청. 정상이면 남기지 않아야 로그 비용이 늘지 않고 다른 기록이 묻히지 않는다.
var quietRoutes = map[string]bool{
	"/health":                            true,
	"/api/v1/notifications/unread-count": true,
	"/api/v1/client-errors":              true, // 받은 내용을 따로 남긴다
}

// LogRequests는 요청마다 번호를 정하고, 끝나면 결과를 한 줄로 남긴다.
//
// 한 줄에 오류 코드, 원인, 걸린 시간, DB 시간이 모두 있으므로
// 느린 이유가 DB인지 코드인지도 이 줄에서 바로 알 수 있다.
func LogRequests(c *gin.Context) {
	start := time.Now()
	req := trace.New(c.GetHeader(trace.Header))
	c.Header(trace.Header, req.ID)
	// 사용자가 화면을 닫아도 저장하던 작업은 끝까지 한다.
	c.Request = c.Request.WithContext(trace.With(context.WithoutCancel(c.Request.Context()), req))

	c.Next()

	status, elapsed := c.Writer.Status(), time.Since(start)
	route := c.FullPath() // /events/:event_id처럼 묶인 주소. 기능별로 모아 볼 때 쓴다
	if quietRoutes[route] && status < 400 && elapsed < slowRequest {
		return
	}

	queries, dbTime := req.DB()
	attrs := []any{
		"method", c.Request.Method,
		"route", route,
		"path", c.Request.URL.Path,
		"status", status,
		"latency_ms", elapsed.Milliseconds(),
		"db_ms", dbTime.Milliseconds(),
		"db_queries", queries,
		"client_ip", c.ClientIP(),
	}
	if userID := c.GetString("userID"); userID != "" {
		attrs = append(attrs, "user_id", userID)
	}
	if code := c.GetString(pkg.CodeKey); code != "" {
		attrs = append(attrs, "code", code)
	}
	if len(c.Errors) > 0 {
		attrs = append(attrs, "error", c.Errors.Last().Error())
	}

	level := slog.LevelInfo
	switch {
	case status >= 500:
		level = slog.LevelError
	case status >= 400 || elapsed >= slowRequest:
		level = slog.LevelWarn
	}
	slog.Log(c.Request.Context(), level, "http request", attrs...)
}

// Recover는 panic이 나도 서버가 꺼지지 않게 하고, 난 위치를 남긴다.
func Recover(c *gin.Context) {
	defer func() {
		if rec := recover(); rec != nil {
			slog.ErrorContext(c.Request.Context(), "panic recovered", "error", fmt.Sprint(rec), "stack", string(debug.Stack()))
			if !c.Writer.Written() {
				pkg.Fail(c, errcode.Panic)
			}
			c.Abort()
		}
	}()
	c.Next()
}
