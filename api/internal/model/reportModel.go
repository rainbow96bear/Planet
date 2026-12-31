package model

import "time"

// Report는 사용자나 일정에 대한 신고다. 신고당한 사람에게는 알리지 않는다.
type Report struct {
	BaseModel
	// 같은 대상을 처리하기 전에 여러 번 신고해도 하나만 남긴다.
	ReporterID   string           `gorm:"type:uuid;not null;index;uniqueIndex:idx_reports_open,where:resolved_at IS NULL"`
	TargetType   ReportTargetType `gorm:"type:varchar(20);not null;uniqueIndex:idx_reports_open,where:resolved_at IS NULL"`
	TargetID     string           `gorm:"type:uuid;not null;uniqueIndex:idx_reports_open,where:resolved_at IS NULL"`
	TargetUserID string           `gorm:"type:uuid;not null;index"` // 신고 대상이거나 신고된 일정의 주인
	Reason       ReportReason     `gorm:"type:varchar(20);not null"`
	Detail       string           `gorm:"type:varchar(500);not null;default:''"`
	// Snapshot은 신고 당시의 내용이다. 신고당한 사람이 고치거나 지워도 확인할 수 있다.
	Snapshot   string     `gorm:"type:text;not null"`
	ResolvedAt *time.Time `gorm:"type:timestamptz"`
}

type ReportTargetType string

const (
	ReportTargetUser  ReportTargetType = "user"
	ReportTargetEvent ReportTargetType = "event"
)

type ReportReason string
