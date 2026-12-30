package dto

import (
	"planet/internal/model"
	"time"
)

type CreateEventRequest struct {
	UserID      string           `json:"-"`
	Title       string           `json:"title" binding:"required"`
	Description string           `json:"description"`
	StartAt     time.Time        `json:"start_at" binding:"required"`
	EndAt       time.Time        `json:"end_at" binding:"required,gtfield=StartAt"`
	Visibility  model.Visibility `json:"visibility" binding:"omitempty,oneof=private orbiters public"`
}

type CreateEventResponse struct {
	ID          string           `json:"id"`
	Title       string           `json:"title"`
	Description string           `json:"description"`
	StartAt     time.Time        `json:"start_at"`
	EndAt       time.Time        `json:"end_at"`
	IsCompleted bool             `json:"is_completed"`
	Visibility  model.Visibility `json:"visibility"`
}

type UpdateEventRequest struct {
	ID          string           `json:"-"`
	UserID      string           `json:"-"`
	Title       string           `json:"title" binding:"required"`
	Description string           `json:"description"`
	StartAt     time.Time        `json:"start_at" binding:"required"`
	EndAt       time.Time        `json:"end_at" binding:"required,gtfield=StartAt"`
	Visibility  model.Visibility `json:"visibility" binding:"required,oneof=private orbiters public"`
}

type UpdateEventResponse struct {
	ID          string           `json:"id"`
	Title       string           `json:"title"`
	Description string           `json:"description"`
	StartAt     time.Time        `json:"start_at"`
	EndAt       time.Time        `json:"end_at"`
	IsCompleted bool             `json:"is_completed"`
	Visibility  model.Visibility `json:"visibility"`
}

type DeleteEventRequest struct {
	ID     string `json:"-"`
	UserID string `json:"-"`
}

type DeleteEventResponse struct {
}

type GetEventsByMonthRequest struct {
	UserID          string `form:"-"`
	RequesterUserId string `form:"-"`
	Year            int    `form:"year" binding:"required"`
	Month           int    `form:"month" binding:"required,min=1,max=12"`
}

type GetEventsByMonthResponse struct {
	ID          string           `json:"id"`
	Title       string           `json:"title"`
	Description string           `json:"description"`
	StartAt     time.Time        `json:"start_at"`
	EndAt       time.Time        `json:"end_at"`
	IsCompleted bool             `json:"is_completed"`
	Visibility  model.Visibility `json:"visibility"`
}

type SetCompletionRequest struct {
	ID     string `json:"-"`
	UserID string `json:"-"`
	// false도 유효한 값이라 필수 여부를 구분하려면 포인터여야 한다.
	IsCompleted *bool `json:"is_completed" binding:"required"`
}

type OrbitEventResponse struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	Nickname     string    `json:"nickname"`
	ProfileImage string    `json:"profile_image"`
	Title        string    `json:"title"`
	StartAt      time.Time `json:"start_at"`
	EndAt        time.Time `json:"end_at"`
}

type GetOrbitEventsByMonthRequest struct {
	OrbiterID string `form:"-"`
	Year      int    `form:"year" binding:"required"`
	Month     int    `form:"month" binding:"required,min=1,max=12"`
}
