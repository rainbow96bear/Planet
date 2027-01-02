package pkg

import (
	"errors"
	"planet/internal/errcode"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// 사용자가 화면에서 직접 입력하는 항목의 이름. 나머지는 화면이 정하는 값이라 이름을 알려도 도움이 되지 않는다.
var fieldNames = map[string]string{
	"Title":       "일정 이름",
	"Description": "메모",
	"Place":       "장소",
	"Link":        "링크",
	"StartAt":     "시작 시각",
	"EndAt":       "종료 시각",
	"Until":       "반복 종료일",
	"Username":    "아이디",
	"Nickname":    "닉네임",
	"Password":    "비밀번호",
	"Detail":      "자세한 내용",
	"Q":           "검색어",
}

// FailBinding은 요청을 읽지 못했을 때 무엇을 고쳐야 하는지 알려 준다.
// 라이브러리의 오류 문구는 영어이고 내부 이름이 들어 있어 그대로 보내지 않는다.
func FailBinding(c *gin.Context, err error) {
	_ = c.Error(err) // 웹이 틀린 값을 보냈을 때 로그에서 어느 항목인지 알 수 있다
	FailWith(c, errcode.BadRequest, gin.H{"message": bindingMessage(err)})
}

func bindingMessage(err error) string {
	unknown := errcode.BadRequest.Message
	var invalid validator.ValidationErrors
	if !errors.As(err, &invalid) {
		return unknown // JSON 형식이 틀렸거나 값의 종류가 다름
	}
	// 여러 개가 틀려도 하나씩 고치면 되므로 첫 번째만 알린다.
	field := invalid[0]
	name, ok := fieldNames[field.Field()]
	if !ok {
		return unknown
	}
	text := field.Kind() == reflect.String
	switch {
	case field.Tag() == "required":
		return name + ": 입력해 주세요"
	case field.Tag() == "gtfield" && field.Param() == "StartAt":
		return name + ": 시작 시각보다 늦어야 합니다"
	case field.Tag() == "min" && text:
		return name + ": " + field.Param() + "자 이상 입력해 주세요"
	case field.Tag() == "max" && text:
		return name + ": " + field.Param() + "자까지 입력할 수 있습니다"
	case field.Tag() == "http_url":
		return name + ": http:// 또는 https://로 시작하는 주소를 입력해 주세요"
	}
	return strings.TrimSpace(name) + ": 올바르지 않은 값입니다"
}
