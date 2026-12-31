package middleware

import (
	"crypto/sha256"
	"crypto/subtle"
	"planet/internal/pkg"

	"github.com/gin-gonic/gin"
)

// InternalKeyHeader의 이름은 web의 lib/server/api.ts와 맞춘다.
const InternalKeyHeader = "X-Internal-Key"

// RequireInternalKey는 우리 웹 서버가 보낸 요청만 받는다.
// API 주소가 알려져도 웹 앞단의 방어(요청 수 제한 등)를 건너뛰고 직접 부를 수 없게 한다.
// 사용자 인증을 대신하지는 않는다.
func RequireInternalKey(key string) gin.HandlerFunc {
	// 길이가 드러나지 않도록 해시끼리 비교한다.
	want := sha256.Sum256([]byte(key))
	return func(c *gin.Context) {
		got := sha256.Sum256([]byte(c.GetHeader(InternalKeyHeader)))
		if subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
			pkg.Fail(c, 403, "허용되지 않은 요청입니다")
			c.Abort()
			return
		}
		c.Next()
	}
}
