package dto

import (
	"planet/internal/storage"
	"time"
)

type CreateUserRequest struct {
	Username string `json:"username" binding:"required,min=4,max=20"`
	Nickname string `json:"nickname" binding:"required,min=2,max=20"`
	Password string `json:"password" binding:"required,min=8,max=72"`

	AgreeTerms   bool `json:"agreeTerms" binding:"required"`
	AgreePrivacy bool `json:"agreePrivacy" binding:"required"`

	// 검사를 통과한 profile_image 파일. 첨부하지 않았으면 nil (JSON 바인딩 대상 아님)
	ProfileImage *storage.Image `json:"-"`
}

type CreateUserResponse struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Nickname  string    `json:"nickname"`
	CreatedAt time.Time `json:"createdAt"`
}

type CreateOAuthUserRequest struct {
	Username string `json:"username"   binding:"required,min=4,max=20"`
	Nickname string `json:"nickname"   binding:"required,min=2,max=20"`

	AgreeTerms   bool `json:"agreeTerms" binding:"required"`
	AgreePrivacy bool `json:"agreePrivacy" binding:"required"`

	TempToken string `json:"-"`

	// 검사를 통과한 profile_image 파일. 첨부하지 않았으면 nil (JSON 바인딩 대상 아님)
	ProfileImage *storage.Image `json:"-"`
}

type CreateOAuthUserResponse struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Nickname  string    `json:"nickname"`
	CreatedAt time.Time `json:"createdAt"`
}

type CheckUsernameRequest struct {
	Username string `form:"username" binding:"required"`
}

type CheckUsernameResponse struct {
	Username  string `json:"username"`
	Available bool   `json:"available"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Username     string `json:"username"`
	Nickname     string `json:"nickname"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type OauthLoginRequest struct {
	Provider string `json:"provider" binding:"required"`
	Code     string `json:"code" binding:"required"`
	State    string `json:"state" binding:"required"`
}

type OauthLoginResponse struct {
	IsNewUser    bool   `json:"is_new_user"`
	TempToken    string `json:"temp_token,omitempty"`    // 신규 유저만
	Username     string `json:"username,omitempty"`      // 기존 유저만
	Nickname     string `json:"nickname,omitempty"`      // 기존 유저만
	AccessToken  string `json:"access_token,omitempty"`  // 기존 유저만
	RefreshToken string `json:"refresh_token,omitempty"` // 기존 유저만
}

type RefreshRequest struct {
	RefreshToken string
}

type RefreshResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}
