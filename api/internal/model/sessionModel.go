package model

import "time"

// Session은 로그인한 기기 하나다. 행을 지우면 그 기기의 로그인이 풀린다.
// DB가 유출돼도 토큰으로 쓸 수 없도록 원문 대신 해시만 저장한다.
type Session struct {
	BaseModel
	UserID    string    `gorm:"type:uuid;not null;index"`
	TokenHash string    `gorm:"type:char(64);not null;uniqueIndex"`
	ExpiresAt time.Time `gorm:"type:timestamptz;not null"`
}
