package dto

import (
	"planet/internal/model"
	"time"
)

// EventScope는 반복 일정을 고치거나 지울 때의 범위다.
type EventScope string

const (
	EventScopeThis      EventScope = "this"      // 이 일정만
	EventScopeFollowing EventScope = "following" // 이 일정부터 이후 모두
)

type EventScopeQuery struct {
	Scope EventScope `form:"scope,default=this" binding:"oneof=this following"`
}

type EventRepeat struct {
	Freq string `json:"freq" binding:"required,oneof=daily weekly monthly"`
	// weekly에서 반복할 요일. 0은 일요일이다. 비우면 시작하는 날의 요일로 정한다.
	Weekdays []time.Weekday `json:"weekdays" binding:"max=7,dive,min=0,max=6"`
	// 마지막 날을 포함한다.
	Until string `json:"until" binding:"required,datetime=2006-01-02"`
}

type CreateEventRequest struct {
	UserID      string `json:"-"`
	Title       string `json:"title" binding:"required,max=255"`
	Description string `json:"description" binding:"max=1000"`
	Place       string `json:"place" binding:"max=100"`
	// 다른 사람이 누르는 주소라 http와 https만 받는다. javascript: 같은 주소는 누른 사람의 화면에서 실행될 수 있다.
	Link         string           `json:"link" binding:"omitempty,max=500,http_url"`
	StartAt      time.Time        `json:"start_at" binding:"required"`
	EndAt        time.Time        `json:"end_at" binding:"required,gtfield=StartAt"`
	Visibility   model.Visibility `json:"visibility" binding:"omitempty,oneof=private orbiters public"`
	RemindBefore *int             `json:"remind_before" binding:"omitempty,min=-1440,max=10080"`
	Repeat       *EventRepeat     `json:"repeat"`
	CopiedFromID *string          `json:"-"`
}

type CreateEventResponse struct {
	ID           string           `json:"id"`
	Title        string           `json:"title"`
	Description  string           `json:"description"`
	Place        string           `json:"place"`
	Link         string           `json:"link"`
	StartAt      time.Time        `json:"start_at"`
	EndAt        time.Time        `json:"end_at"`
	IsCompleted  bool             `json:"is_completed"`
	Visibility   model.Visibility `json:"visibility"`
	RemindBefore *int             `json:"remind_before"`
	SeriesID     *string          `json:"series_id"`
}

type UpdateEventRequest struct {
	ID          string `json:"-"`
	UserID      string `json:"-"`
	Title       string `json:"title" binding:"required,max=255"`
	Description string `json:"description" binding:"max=1000"`
	Place       string `json:"place" binding:"max=100"`
	// 다른 사람이 누르는 주소라 http와 https만 받는다. javascript: 같은 주소는 누른 사람의 화면에서 실행될 수 있다.
	Link         string           `json:"link" binding:"omitempty,max=500,http_url"`
	StartAt      time.Time        `json:"start_at" binding:"required"`
	EndAt        time.Time        `json:"end_at" binding:"required,gtfield=StartAt"`
	Visibility   model.Visibility `json:"visibility" binding:"required,oneof=private orbiters public"`
	RemindBefore *int             `json:"remind_before" binding:"omitempty,min=-1440,max=10080"`
	Scope        EventScope       `json:"-"`
}

type UpdateEventResponse struct {
	ID           string           `json:"id"`
	Title        string           `json:"title"`
	Description  string           `json:"description"`
	Place        string           `json:"place"`
	Link         string           `json:"link"`
	StartAt      time.Time        `json:"start_at"`
	EndAt        time.Time        `json:"end_at"`
	IsCompleted  bool             `json:"is_completed"`
	Visibility   model.Visibility `json:"visibility"`
	RemindBefore *int             `json:"remind_before"`
	SeriesID     *string          `json:"series_id"`
	Hidden       bool             `json:"hidden"`
	CopiedFromID *string          `json:"copied_from_id"`
	Canceled     bool             `json:"canceled"`
}

type DeleteEventRequest struct {
	ID     string     `json:"-"`
	UserID string     `json:"-"`
	Scope  EventScope `json:"-"`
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
	Place       string           `json:"place"`
	Link        string           `json:"link"`
	StartAt     time.Time        `json:"start_at"`
	EndAt       time.Time        `json:"end_at"`
	IsCompleted bool             `json:"is_completed"`
	Visibility  model.Visibility `json:"visibility"`
	// 본인에게만 알려 준다.
	RemindBefore *int    `json:"remind_before"`
	SeriesID     *string `json:"series_id"`
	Hidden       bool    `json:"hidden"`         // 운영자가 다른 사람에게 보이지 않게 했는지
	CopiedFromID *string `json:"copied_from_id"` // 다른 사람의 일정을 추가한 것이면 원래 일정

	Canceled bool `json:"canceled"` // 추가한 뒤 원래 일정이 취소됐는지
}

// EventDetailResponse는 일정 상세 페이지에 필요한 모든 값이다.
type EventDetailResponse struct {
	GetEventsByMonthResponse

	OwnerID           string `json:"owner_id"`
	OwnerUsername     string `json:"owner_username"`
	OwnerNickname     string `json:"owner_nickname"`
	OwnerProfileImage string `json:"owner_profile_image"`
	IsOwner           bool   `json:"is_owner"`
	HiddenReason      string `json:"hidden_reason,omitempty"` // 본인에게만 알려 준다

	LikeCount  int64 `json:"like_count"`
	CheerCount int64 `json:"cheer_count"`
	IsLiked    bool  `json:"is_liked"`
	IsCheered  bool  `json:"is_cheered"`

	// 내 일정에 이미 추가했는지
	IsCopied bool `json:"is_copied"`
	IsGoing  bool `json:"is_going"`

	GoingCount int64 `json:"going_count"`
	// 가는 사람 중 내가 볼 수 있는 사람. 일정을 올린 사람은 모두, 나머지는 자기가 Orbit한 사람만 본다.
	// 나는 IsGoing으로 알 수 있어 뺀다.
	GoingPeople []*EventAttendee `json:"going_people"`
}

type EventAttendee struct {
	Username     string `json:"username"`
	Nickname     string `json:"nickname"`
	ProfileImage string `json:"profile_image"`
}

type CopyEventRequest struct {
	ID           string `json:"-"`
	UserID       string `json:"-"`
	RemindBefore *int   `json:"remind_before" binding:"omitempty,min=-1440,max=10080"`
	// 간다고 알릴지. false면 나만 보게 추가한다.
	Going bool `json:"going"`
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
	Place        string    `json:"place"`
	StartAt      time.Time `json:"start_at"`
	EndAt        time.Time `json:"end_at"`
}

type GetOrbitEventsByMonthRequest struct {
	OrbiterID string `form:"-"`
	Year      int    `form:"year" binding:"required"`
	Month     int    `form:"month" binding:"required,min=1,max=12"`
}
