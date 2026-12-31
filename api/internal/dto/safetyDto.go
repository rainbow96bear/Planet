package dto

import (
	"planet/internal/model"
	"time"
)

type BlockedUserResponse struct {
	UserID       string    `json:"user_id"`
	Username     string    `json:"username"`
	Nickname     string    `json:"nickname"`
	ProfileImage string    `json:"profile_image"`
	CreatedAt    time.Time `json:"created_at"`
}

type CreateReportRequest struct {
	ReporterID string                 `json:"-"`
	TargetType model.ReportTargetType `json:"target_type" binding:"required,oneof=user event"`
	TargetID   string                 `json:"target_id" binding:"required,uuid"`
	Reason     model.ReportReason     `json:"reason" binding:"required,oneof=spam abuse sexual impersonation privacy other"`
	Detail     string                 `json:"detail" binding:"max=500"`
}
