package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	BaseModel

	Username string `gorm:"uniqueIndex;not null;type:varchar(20)"`
	Nickname string `gorm:"uniqueIndex;not null;type:varchar(20)"`

	Password string

	Email string `gorm:"index;type:varchar(254)"`

	// 소셜 계정 하나로 동시에 가입 요청을 보내도 계정이 하나만 생기도록 유니크 제약을 건다.
	Provider   string `gorm:"default:'local';not null;type:varchar(20);uniqueIndex:idx_users_social,where:provider <> 'local'"` // "local", "kakao", "naver", ProviderTest
	ProviderID string `gorm:"uniqueIndex:idx_users_social,where:provider <> 'local'"`

	UserStatus string `gorm:"default:'active';not null;type:varchar(20)"` // "active", "suspended", "banned"

	BanReason string // 정지된 사람이 로그인할 때 보여준다
	BannedAt  *time.Time

	LastLoginAt *time.Time

	ProfileImage string

	// OrbitApproval이 켜져 있으면 비공개 계정이다. Orbit 요청을 직접 수락해야 한다.
	OrbitApproval bool `gorm:"not null;default:false"`

	// 종류별로 푸시를 받을지. 꺼도 앱 안의 알림 목록에는 남는다.
	PushOrbit    bool `gorm:"not null;default:true"`
	PushReaction bool `gorm:"not null;default:true"`
	PushReminder bool `gorm:"not null;default:true"`

	TermsVersion   string
	PrivacyVersion string

	TermsAgreedAt   *time.Time
	PrivacyAgreedAt *time.Time

	DeletedAt gorm.DeletedAt `gorm:"index;type:timestamptz"`
}

// ProviderTest는 로컬 테스트 계정이다. 비밀번호가 없고 TEST_DATA를 켰을 때만 들어갈 수 있다.
const ProviderTest = "test"

const (
	UserStatusActive    = "active"
	UserStatusSuspended = "suspended"
	UserStatusBanned    = "banned"
)
