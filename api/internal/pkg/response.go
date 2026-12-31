package pkg

import (
	"errors"
	"planet/internal/errcode"
	"planet/internal/trace"

	"github.com/gin-gonic/gin"
)

func Success(c *gin.Context, status int, data interface{}) {
	c.JSON(status, data)
}

// Fail은 오류 코드와 요청 번호를 함께 보낸다. 사용자가 둘을 알려 주면 로그에서 바로 찾을 수 있다.
func Fail(c *gin.Context, code errcode.Code) { FailWith(c, code, nil) }

// FailWith는 code의 문구를 바꾸거나 다른 값을 더해 보낼 때 쓴다.
func FailWith(c *gin.Context, code errcode.Code, extra gin.H) {
	body := gin.H{"code": code.ID, "message": code.Message}
	if r := trace.From(c.Request.Context()); r != nil {
		body["request_id"] = r.ID
	}
	for k, v := range extra {
		body[k] = v
	}
	c.Set(CodeKey, code.ID)
	c.JSON(code.Status, gin.H{"error": body})
}

// FailErr는 서비스가 준 오류에 응답한다. 이유를 아는 오류(errcode.Code)는 그대로 알리고,
// 나머지는 fallback으로 바꾼다. DB 오류 같은 실제 원인은 요청 로그에만 남긴다.
func FailErr(c *gin.Context, err error, fallback errcode.Code) {
	var code errcode.Code
	if errors.As(err, &code) {
		Fail(c, code)
		return
	}
	_ = c.Error(err)
	Fail(c, fallback)
}

// CodeKey는 요청 로그가 오류 코드를 읽는 자리다.
const CodeKey = "errorCode"
