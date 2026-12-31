package handler

import (
	"planet/internal/dto"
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

// bindPage는 목록을 어디부터 볼지 읽는다. 값이 잘못됐으면 응답을 쓰고 false를 반환한다.
func bindPage(c *gin.Context) (dto.PageQuery, bool) {
	var page dto.PageQuery
	if err := c.ShouldBindQuery(&page); err != nil {
		pkg.FailBinding(c, err)
		return page, false
	}
	return page, true
}
