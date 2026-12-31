package handler

import (
	"planet/internal/pkg"
	"planet/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// 주소에 ID가 들어가는 자리와, 그런 ID가 없을 때의 오류
var idParams = map[string]error{
	"event_id": service.ErrEventNotFound,
	"userid":   service.ErrUserNotFound,
}

// requireValidIDs는 형식이 틀린 ID를 없는 것으로 처리한다.
// 그대로 조회하면 DB가 형식 오류를 내 서버 장애로 기록된다.
func requireValidIDs(c *gin.Context) {
	for _, param := range c.Params {
		if notFound, ok := idParams[param.Key]; ok && uuid.Validate(param.Value) != nil {
			pkg.Fail(c, 404, notFound.Error())
			c.Abort()
			return
		}
	}
}
