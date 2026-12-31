package model

type Notification struct {
	BaseModel
	ReceiverID string                 `gorm:"type:uuid;not null;index:idx_noti_unique,unique"`
	ActorID    string                 `gorm:"type:uuid;not null;index:idx_noti_unique,unique"`
	TargetID   string                 `gorm:"type:uuid;index:idx_noti_unique,unique"`
	TargetType NotificationTargetType `gorm:"type:varchar(50);index:idx_noti_unique,unique"`
	Type       NotificationType       `gorm:"type:varchar(50);not null;index:idx_noti_unique,unique"`
	IsRead     bool                   `gorm:"default:false"`
}

type NotificationType string

const (
	NotificationTypeOrbitEntered   NotificationType = "orbit_entered"   // 승인 없이 바로 Orbit
	NotificationTypeOrbitRequested NotificationType = "orbit_requested" // 수락을 기다리는 요청
	NotificationTypeOrbitAccepted  NotificationType = "orbit_accepted"  // 내 요청이 수락됨
	NotificationTypeReaction       NotificationType = "reaction"
	NotificationTypeEventReminder  NotificationType = "event_reminder" // 내 일정이 곧 시작함. ActorID는 본인이다
	NotificationTypeEventHidden    NotificationType = "event_hidden"   // 운영자가 내 일정을 숨김. ActorID는 본인이다
	NotificationTypeComment        NotificationType = "comment"
)

type NotificationTargetType string

const (
	NotificationTargetTypeEvent NotificationTargetType = "event"
	NotificationTargetTypeUser  NotificationTargetType = "user"
)
