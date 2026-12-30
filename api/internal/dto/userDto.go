package dto

import (
	"planet/internal/model"
	"planet/internal/storage"
)

type GetProfileRequest struct {
	UserId          string
	RequesterUserId string
}

type GetProfileResponse struct {
	Username      string            `json:"username"`
	Nickname      string            `json:"nickname"`
	ProfileImage  string            `json:"profile_image"`
	IsOwner       bool              `json:"is_owner"`
	OrbitStatus   model.OrbitStatus `json:"orbit_status"`
	OrbitApproval bool              `json:"orbit_approval"`
	Gravity       int64             `json:"gravity"`
	Orbit         int64             `json:"orbit"`
}

type GetMeRequest struct {
	UserID string `json:"-"`
}

type GetMeResponse struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	ProfileImage string `json:"profile_image"`
}

type UpdateProfileRequest struct {
	UserID   string `json:"-"`
	Nickname string `json:"nickname" binding:"required"`
	// 보내지 않으면 기존 설정을 유지한다.
	OrbitApproval *bool `json:"orbit_approval"`
}

type UpdateProfileResponse struct {
	UserID   string `json:"userid"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
}

type UploadProfileImageRequest struct {
	UserID string         `json:"-"`
	Image  *storage.Image `json:"-"`
}

type UploadProfileImageResponse struct {
	ProfileImage string `json:"profile_image"`
}
