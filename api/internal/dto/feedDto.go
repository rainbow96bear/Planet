package dto

import "time"

type GetFeedRequest struct {
}

type GetFeedResponse struct {
	FeedID            string    `json:"feed_id"`
	ActorID           string    `json:"actor_id"`
	ActorUsername     string    `json:"actor_username"`
	ActorNickname     string    `json:"actor_nickname"`
	ActorProfileImage string    `json:"actor_profile_image"`
	Type              string    `json:"type"`
	EventID           string    `json:"event_id"`
	EventStartAt      time.Time `json:"event_start_at"`
	EventTitle        *string   `json:"event_title,omitempty"`
	LikeCount         int       `json:"like_count"`
	CheerCount        int       `json:"cheer_count"`
	IsLiked           bool      `json:"is_liked"`
	IsCheered         bool      `json:"is_cheered"`
	CreatedAt         time.Time `json:"created_at"`
}
