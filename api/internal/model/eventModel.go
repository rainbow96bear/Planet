package model

import (
	"time"

	"gorm.io/gorm"
)

type Event struct {
	BaseModel
	UserID      string         `gorm:"type:uuid;not null;index"`
	User        User           `gorm:"foreignKey:UserID"`
	Title       string         `gorm:"not null;size:255"`
	Description string         `gorm:"size:1000"`
	StartAt     time.Time      `gorm:"not null;index"`
	EndAt       time.Time      `gorm:"not null"`
	IsCompleted bool           `gorm:"not null;default:false"`
	Visibility  Visibility     `gorm:"type:varchar(20);not null;default:private"`
	Reactions   []Reaction     `gorm:"foreignKey:EventID"`
	Feeds       []Feed         `gorm:"foreignKey:EventID"`
	DeletedAt   gorm.DeletedAt `gorm:"index;type:timestamptz"`
}

// Visibility는 일정을 볼 수 있는 범위다. 작성자 본인은 항상 볼 수 있다.
type Visibility string

const (
	VisibilityPrivate  Visibility = "private"  // 나만 보기
	VisibilityOrbiters Visibility = "orbiters" // 작성자를 Orbit한 사람 (수락된 경우만)
	VisibilityPublic   Visibility = "public"   // 비로그인 사용자를 포함한 모두
)
