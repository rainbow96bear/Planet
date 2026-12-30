package dto

import "planet/internal/model"

type AddReactionRequest struct {
	EventID      string             `json:"-"`
	UserID       string             `json:"-"`
	EventOwnerID string             `json:"-"`
	Type         model.ReactionType `json:"type" binding:"required,oneof=like cheer"`
}

type AddReactionResponse struct {
	EventID string             `json:"event_id"`
	Type    model.ReactionType `json:"type"`
}

type RemoveReactionRequest struct {
	EventID string `json:"-"`
	UserID  string `json:"-"`
	Type    string `json:"type" binding:"required,oneof=like cheer"`
}
