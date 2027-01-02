package dto

import (
	"planet/internal/storage"
	"time"
)

type CreateUserRequest struct {
	Username string `json:"username" binding:"required,min=4,max=20"`
	Nickname string `json:"nickname" binding:"required,min=2,max=20"`
	Password string `json:"password" binding:"required,min=8,max=72"`

	// 비공개 계정으로 시작할지. 고르지 않으면 공개 계정이다.
	OrbitApproval bool `json:"orbitApproval"`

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

	// 비공개 계정으로 시작할지. 고르지 않으면 공개 계정이다.
	OrbitApproval bool `json:"orbitApproval"`

	AgreeTerms   bool `json:"agreeTerms" binding:"required"`
	AgreePrivacy bool `json:"agreePrivacy" binding:"required"`

	TempToken string `json:"-"`

	// 검사를 통과한 profile_image 파일. 첨부하지 않았으면 nil (JSON 바인딩 대상 아님)
	ProfileImage *storage.Image `json:"-"`
}

// SessionTokens는 로그인에 성공했을 때 주는 토큰이다. 웹 서버가 쿠키에 담고 브라우저에는 넘기지 않는다.
type SessionTokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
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
	Username string `json:"username"`
	SessionTokens
}

// TestAccount는 로컬에서 비밀번호 없이 들어가는 계정이다.
type TestAccount struct {
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Note     string `json:"note"` // 무엇을 확인할 때 쓰는지
}

type TestLoginRequest struct {
	Username string `json:"username" binding:"required"`
}

type OauthLoginRequest struct {
	Provider string `json:"provider" binding:"required"`
	Code     string `json:"code" binding:"required"`
	State    string `json:"state" binding:"required"`
}

type OauthLoginResponse struct {
	IsNewUser      bool   `json:"is_new_user"`
	TempToken      string `json:"temp_token,omitempty"` // 신규 유저만
	*SessionTokens        // 기존 유저만
}
