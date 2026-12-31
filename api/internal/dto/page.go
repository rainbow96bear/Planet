package dto

import "time"

// PageQuery는 최신순 목록을 이어서 볼 때 마지막으로 본 항목을 가리킨다. 비어 있으면 처음부터다.
// 순번(offset)과 달리, 보는 사이 새 항목이 생겨도 같은 것을 두 번 보여주거나 건너뛰지 않는다.
type PageQuery struct {
	Before   *time.Time `form:"before" binding:"required_with=BeforeID" time_format:"2006-01-02T15:04:05.999999999Z07:00"`
	BeforeID string     `form:"before_id" binding:"required_with=Before,omitempty,uuid"`
}
