package pkg

import (
	"errors"
	"net/http/httptest"
	"planet/internal/errcode"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestFailErrHidesCause(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/v1/events", nil)

	FailErr(c, errors.New(`violates foreign key constraint "fk_events_user"`), errcode.EventCreateFailed)

	if w.Code != 500 {
		t.Fatalf("status = %d, want 500", w.Code)
	}
	if strings.Contains(w.Body.String(), "fk_events_user") {
		t.Fatalf("내부 오류 내용이 응답에 있다: %s", w.Body.String())
	}
}
