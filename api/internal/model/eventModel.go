package model

import (
	"time"

	"gorm.io/gorm"
)

type Event struct {
	BaseModel
	UserID      string     `gorm:"type:uuid;not null;index;uniqueIndex:idx_events_copy"`
	User        User       `gorm:"foreignKey:UserID"`
	Title       string     `gorm:"not null;size:255"`
	Description string     `gorm:"size:1000"`
	Place       string     `gorm:"size:100;not null;default:''"`
	Link        string     `gorm:"size:500;not null;default:''"` // http 또는 https 주소
	StartAt     time.Time  `gorm:"not null;index"`
	EndAt       time.Time  `gorm:"not null"`
	IsCompleted bool       `gorm:"not null;default:false"`
	Visibility  Visibility `gorm:"type:varchar(20);not null;default:private"`
	// 함께 등록한 반복 일정이 공유하는 ID. 반복하지 않으면 nil이다.
	// 반복할 날마다 행을 따로 만들어 완료, 반응, 알림이 하루 단위로 동작한다.
	SeriesID *string `gorm:"type:uuid;index"`
	// 다른 사람의 일정을 내 일정에 추가했을 때 원래 일정의 ID. 같은 일정은 한 번만 추가할 수 있다.
	CopiedFromID *string `gorm:"type:uuid;uniqueIndex:idx_events_copy,where:copied_from_id IS NOT NULL AND deleted_at IS NULL"`
	// 추가한 일정에 간다고 표시했는지. 나만 보려고 추가했으면 false다.
	Going bool `gorm:"not null;default:false"`
	// 추가한 뒤 원래 일정이 취소된 시각. 내 일정은 지우지 않고 취소됐다고 표시한다.
	CanceledAt *time.Time `gorm:"type:timestamptz"`
	// 시작 몇 분 전에 알릴지. 음수면 시작한 뒤다(종일 일정의 당일 오전 9시 = -540). nil이면 알리지 않는다.
	RemindBefore *int
	// 앞으로 알릴 시각. 알렸거나 알릴 것이 없으면 nil이다.
	RemindAt *time.Time `gorm:"type:timestamptz;index"`
	// 운영자가 신고를 확인하고 다른 사람에게 보이지 않게 한 시각과 이유. 작성자는 계속 볼 수 있다.
	HiddenAt     *time.Time     `gorm:"type:timestamptz"`
	HiddenReason string         `gorm:"size:200;not null;default:''"`
	Reactions    []Reaction     `gorm:"foreignKey:EventID"`
	Feeds        []Feed         `gorm:"foreignKey:EventID"`
	DeletedAt    gorm.DeletedAt `gorm:"index;type:timestamptz"`
}

// Visibility는 일정을 볼 수 있는 범위다. 작성자 본인은 항상 볼 수 있다.
type Visibility string

const (
	VisibilityPrivate  Visibility = "private"  // 나만 보기
	VisibilityOrbiters Visibility = "orbiters" // 작성자를 Orbit한 사람 (수락된 경우만)
	VisibilityPublic   Visibility = "public"   // 비로그인 사용자를 포함한 모두
)
