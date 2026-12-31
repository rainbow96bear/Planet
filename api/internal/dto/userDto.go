package dto

import (
	"planet/internal/model"
	"planet/internal/storage"
)

type GetProfileRequest struct {
	Username        string
	RequesterUserId string
}

type GetProfileResponse struct {
	ID            string            `json:"id"`
	Username      string            `json:"username"`
	Nickname      string            `json:"nickname"`
	ProfileImage  string            `json:"profile_image"`
	IsOwner       bool              `json:"is_owner"`
	OrbitStatus   model.OrbitStatus `json:"orbit_status"`
	OrbitApproval bool              `json:"orbit_approval"`
	IsBlocked     bool              `json:"is_blocked"` // 내가 차단한 사람인지
	Gravity       int64             `json:"gravity"`
	Orbit         int64             `json:"orbit"`
}

// GetMeResponse는 로그인한 본인의 정보다.
type GetMeResponse struct {
	GetProfileResponse
	// 내가 Orbit한 사람의 닉네임. 먼저 Orbit한 순서이며, 화면에서 사람마다 다른 색을 나눌 때 쓴다.
	OrbitNicknames []string `json:"orbit_nicknames"`
}

type UpdateProfileRequest struct {
	UserID   string `json:"-"`
	Nickname string `json:"nickname" binding:"required,min=2,max=20"`
	// 보내지 않으면 기존 설정을 유지한다.
	OrbitApproval *bool `json:"orbit_approval"`
}

type UpdateProfileResponse struct {
	UserID   string `json:"userid"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
}

type DeleteAccountRequest struct {
	Username string `json:"username" binding:"required"`
}

type UploadProfileImageRequest struct {
	UserID string         `json:"-"`
	Image  *storage.Image `json:"-"`
}

type UploadProfileImageResponse struct {
	ProfileImage string `json:"profile_image"`
}
