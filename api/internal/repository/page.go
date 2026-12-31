package repository

import (
	"planet/internal/dto"

	"gorm.io/gorm"
)

// newestFirst는 table을 최신순으로 정렬하고 page가 가리키는 항목 다음부터 limit개를 고른다.
// 같은 시각에 만든 항목의 순서가 바뀌지 않도록 id까지 비교한다.
func newestFirst(db *gorm.DB, table string, page dto.PageQuery, limit int) *gorm.DB {
	if page.Before != nil {
		db = db.Where("("+table+".created_at, "+table+".id) < (?, ?)", *page.Before, page.BeforeID)
	}
	return db.Order(table + ".created_at DESC, " + table + ".id DESC").Limit(limit)
}
