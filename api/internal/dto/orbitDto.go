package dto

import (
	"planet/internal/model"
	"time"
)

type OrbitRequest struct {
	OrbiterID string
	OrbitedID string
}

type OrbitStatusResponse struct {
	OrbitStatus model.OrbitStatus `json:"orbit_status"`
}

type GetOrbitersRequest struct {
	UserID string            `form:"-"`
	Status model.OrbitStatus `form:"status" binding:"required,oneof=pending accepted"`
}

type OrbiterResponse struct {
	UserID       string    `json:"user_id"`
	Username     string    `json:"username"`
	Nickname     string    `json:"nickname"`
	ProfileImage string    `json:"profile_image"`
	CreatedAt    time.Time `json:"created_at"`
}
