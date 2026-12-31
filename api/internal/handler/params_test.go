package handler

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequireValidIDs(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	v1 := r.Group("", requireValidIDs)
	ok := func(c *gin.Context) { c.Status(204) }
	v1.GET("/events/:event_id", ok)
	v1.GET("/users/:userid", ok)
	v1.GET("/profiles/:username", ok)

	for path, want := range map[string]int{
		"/events/00000000-0000-4000-8000-000000000000": 204,
		"/events/abc":        404,
		"/users/1":           404,
		"/profiles/rainbow1": 204, // 아이디는 uuid가 아니다
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want {
			t.Errorf("%s = %d, want %d", path, w.Code, want)
		}
	}
}
