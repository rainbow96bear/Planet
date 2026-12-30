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
}

type GetUnreadCountResponse struct {
	Count int64 `json:"count"`
}
