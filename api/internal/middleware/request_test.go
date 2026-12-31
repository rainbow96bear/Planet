package middleware

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http/httptest"
	"planet/internal/errcode"
	"planet/internal/pkg"
	"planet/internal/pkg/logger"
	"planet/internal/trace"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// send는 요청 하나를 보내고 응답과 그동안 남은 로그를 돌려준다.
func send(t *testing.T, path, id string) (*httptest.ResponseRecorder, []map[string]any) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	var out bytes.Buffer
	before := slog.Default()
	slog.SetDefault(slog.New(logger.WithRequestID(slog.NewJSONHandler(&out, nil))))
	defer slog.SetDefault(before)

	r := gin.New()
	r.Use(LogRequests, Recover)
	r.GET("/health", func(c *gin.Context) { c.Status(200) })
	r.GET("/ok/:id", func(c *gin.Context) { c.Status(200) })
	r.GET("/panic", func(*gin.Context) { panic("boom") })
	r.GET("/known", func(c *gin.Context) { pkg.FailErr(c, errcode.EventNotFound, errcode.EventLoadFailed) })
	r.GET("/db", func(c *gin.Context) {
		slog.ErrorContext(c.Request.Context(), "from service")
		pkg.FailErr(c, errors.New("connection refused"), errcode.EventLoadFailed)
	})

	req := httptest.NewRequest("GET", path, nil)
	req.Header.Set(trace.Header, id)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var logs []map[string]any
	for line := range strings.Lines(out.String()) {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("JSON 한 줄이 아니다: %s", line)
		}
		logs = append(logs, entry)
	}
	return w, logs
}

func TestErrorIsTraceable(t *testing.T) {
	w, logs := send(t, "/db", "7F3K2A9Q")

	var body struct{ Error map[string]string }
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if w.Code != 500 || body.Error["code"] != "EVENT-902" || body.Error["request_id"] != "7F3K2A9Q" {
		t.Errorf("응답 = %d %s", w.Code, w.Body)
	}
	if strings.Contains(w.Body.String(), "connection refused") {
		t.Error("실제 원인이 응답에 있다")
	}
	if len(logs) != 2 {
		t.Fatalf("로그 %d줄, want 2", len(logs))
	}
	for _, l := range logs {
		if l["request_id"] != "7F3K2A9Q" {
			t.Errorf("번호가 없는 로그: %v", l)
		}
	}
	if l := logs[1]; l["code"] != "EVENT-902" || l["error"] != "connection refused" || l["level"] != "ERROR" {
		t.Errorf("요청 로그 = %v", l)
	}
}

func TestKnownErrorKeepsItsCode(t *testing.T) {
	w, logs := send(t, "/known", "")
	if w.Code != 404 || logs[0]["code"] != "EVENT-301" || logs[0]["level"] != "WARN" {
		t.Errorf("status %d, 로그 %v", w.Code, logs[0])
	}
}

func TestPanicReturnsCode(t *testing.T) {
	w, logs := send(t, "/panic", "")
	if w.Code != 500 || !strings.Contains(w.Body.String(), "SYS-901") || len(logs) != 2 {
		t.Errorf("응답 = %d %s, 로그 %d줄", w.Code, w.Body, len(logs))
	}
}

func TestRequestID(t *testing.T) {
	// 로그에 아무 글자나 심지 못하게, 우리 형식이 아닌 번호는 버린다.
	for _, id := range []string{"", "short", "7f3k2a9q", "AAAAAAA\"", "AAAAAAAAA"} {
		w, _ := send(t, "/ok/1", id)
		if got := w.Header().Get(trace.Header); got == id || !trace.ValidID(got) {
			t.Errorf("%q → %q", id, got)
		}
	}
}

func TestQuietRoutes(t *testing.T) {
	if _, logs := send(t, "/health", ""); len(logs) != 0 {
		t.Errorf("정상 확인 요청이 남았다: %v", logs)
	}
	if _, logs := send(t, "/ok/1", ""); len(logs) != 1 || logs[0]["route"] != "/ok/:id" {
		t.Errorf("로그 = %v", logs)
	}
}
