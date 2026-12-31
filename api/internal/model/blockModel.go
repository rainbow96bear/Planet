package model

// Block은 Blocker가 Blocked를 차단한 기록이다.
// 한쪽만 차단해도 두 사람은 서로의 일정을 볼 수 없다.
type Block struct {
	BaseModel
	BlockerID string `gorm:"type:uuid;not null;uniqueIndex:idx_blocker_blocked"`
	BlockedID string `gorm:"type:uuid;not null;uniqueIndex:idx_blocker_blocked;index"`
}
