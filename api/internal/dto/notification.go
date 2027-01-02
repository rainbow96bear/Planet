package dto

import "time"

type GetNotificationsResponse struct {
	ID                string    `json:"id"`
	ActorID           string    `json:"actor_id"`
	ActorUsername     string    `json:"actor_username"`
	ActorNickname     string    `json:"actor_nickname"`
	ActorProfileImage string    `json:"actor_profile_image"`
	Type              string    `json:"type"`
	IsRead            bool      `json:"is_read"`
	CreatedAt         time.Time `json:"created_at"`

	// 일정에 대한 알림(반응, 일정 알림)에만 있다.
	EventID string `json:"event_id,omitempty"`

	// 일정 이름을 함께 보여주는 알림(event_로 시작)에만 있다.
	EventTitle string `json:"event_title,omitempty"`

	// 내 달력에서 볼 알림(event_reminder, event_changed, event_canceled)에만 있다.
	EventStartAt *time.Time `json:"event_start_at,omitempty"`
	EventEndAt   *time.Time `json:"event_end_at,omitempty"`
}

type GetUnreadCountResponse struct {
	Count int64 `json:"count"`
}
