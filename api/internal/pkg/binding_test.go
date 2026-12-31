package pkg

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestBindingMessage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	type request struct {
		Title string `json:"title" binding:"required,max=5"`
		Scope string `json:"scope" binding:"omitempty,oneof=this"`
	}
	for body, want := range map[string]string{
		`{}`:                        "일정 이름: 입력해 주세요",
		`{"title":"가나다라마바"}`:        "일정 이름: 5자까지 입력할 수 있습니다",
		`{"title":"가","scope":"x"}`: "요청 내용이 올바르지 않습니다",
		`{"title":1}`:               "요청 내용이 올바르지 않습니다",
		`{`:                         "요청 내용이 올바르지 않습니다",
	} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("POST", "/", strings.NewReader(body))
		var req request
		if got := bindingMessage(c.ShouldBindJSON(&req)); got != want {
			t.Errorf("%s = %q, want %q", body, got, want)
		}
	}
}
