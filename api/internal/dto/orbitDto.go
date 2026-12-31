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

// GetOrbitUsersRequest는 Orbit 관계인 사람의 목록을 찾는다. pending이면 아직 수락되지 않은 요청이다.
type GetOrbitUsersRequest struct {
	UserID string            `form:"-"`
	Status model.OrbitStatus `form:"status" binding:"required,oneof=pending accepted"`
}

type OrbitUserResponse struct {
	UserID       string    `json:"user_id"`
	Username     string    `json:"username"`
	Nickname     string    `json:"nickname"`
	ProfileImage string    `json:"profile_image"`
	CreatedAt    time.Time `json:"created_at"`
}
