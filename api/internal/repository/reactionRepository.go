package repository

import (
	"context"
	"planet/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ReactionRepository interface {
	Upsert(ctx context.Context, tx *gorm.DB, reaction *model.Reaction) error
	Delete(ctx context.Context, tx *gorm.DB, eventID, userID string, reactionType model.ReactionType) error
	Summarize(ctx context.Context, eventID, viewerID string) (*ReactionSummary, error)
	DeleteByEventIDs(ctx context.Context, tx *gorm.DB, eventIDs []string) error
}

// ReactionSummary는 한 일정의 반응 수와 viewer가 누른 반응이다.
type ReactionSummary struct {
	LikeCount  int64
	CheerCount int64
	IsLiked    bool
	IsCheered  bool
}

type reactionRepository struct {
	db *gorm.DB
}

func NewReactionRepository(db *gorm.DB) ReactionRepository {
	return &reactionRepository{db: db}
}

func (r *reactionRepository) getDB(ctx context.Context, tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db.WithContext(ctx)
}

func (r *reactionRepository) Upsert(ctx context.Context, tx *gorm.DB, reaction *model.Reaction) error {
	return r.getDB(ctx, tx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(reaction).Error
}

func (r *reactionRepository) Summarize(ctx context.Context, eventID, viewerID string) (*ReactionSummary, error) {
	viewer := nullableID(viewerID)
	var summary ReactionSummary
	err := r.db.WithContext(ctx).Model(&model.Reaction{}).
		Select(`
			COUNT(*) FILTER (WHERE type = 'like')                            AS like_count,
			COUNT(*) FILTER (WHERE type = 'cheer')                           AS cheer_count,
			COALESCE(BOOL_OR(type = 'like'  AND user_id = ?), false) AS is_liked,
			COALESCE(BOOL_OR(type = 'cheer' AND user_id = ?), false) AS is_cheered
		`, viewer, viewer).
		Where("event_id = ?", eventID).
		Scan(&summary).Error
	return &summary, err
}

func (r *reactionRepository) Delete(ctx context.Context, tx *gorm.DB, eventID, userID string, reactionType model.ReactionType) error {
	return r.getDB(ctx, tx).
		Where("event_id = ? AND user_id = ? AND type = ?", eventID, userID, reactionType).
		Delete(&model.Reaction{}).Error
}

func (r *reactionRepository) DeleteByEventIDs(ctx context.Context, tx *gorm.DB, eventIDs []string) error {
	return r.getDB(ctx, tx).
		Where("event_id IN ?", eventIDs).
		Delete(&model.Reaction{}).Error
}
