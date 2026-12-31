package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequireInternalKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/", RequireInternalKey("secret"), func(c *gin.Context) { c.Status(http.StatusOK) })

	for key, want := range map[string]int{"secret": 200, "": 503, "secre": 503, "Secret": 503} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		if key != "" {
			req.Header.Set(InternalKeyHeader, key)
		}
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)
		if res.Code != want {
			t.Errorf("%q: %d, want %d", key, res.Code, want)
		}
	}
}
