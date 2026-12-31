package repository

import (
	"planet/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ReactionRepository interface {
	Upsert(tx *gorm.DB, reaction *model.Reaction) error
	Delete(tx *gorm.DB, eventID, userID string, reactionType model.ReactionType) error
	Summarize(eventID, viewerID string) (*ReactionSummary, error)
	DeleteByEventIDs(tx *gorm.DB, eventIDs []string) error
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

func (r *reactionRepository) getDB(tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db
}

func (r *reactionRepository) Upsert(tx *gorm.DB, reaction *model.Reaction) error {
	return r.getDB(tx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(reaction).Error
}

func (r *reactionRepository) Summarize(eventID, viewerID string) (*ReactionSummary, error) {
	viewer := nullableID(viewerID)
	var summary ReactionSummary
	err := r.db.Model(&model.Reaction{}).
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

func (r *reactionRepository) Delete(tx *gorm.DB, eventID, userID string, reactionType model.ReactionType) error {
	return r.getDB(tx).
		Where("event_id = ? AND user_id = ? AND type = ?", eventID, userID, reactionType).
		Delete(&model.Reaction{}).Error
}

func (r *reactionRepository) DeleteByEventIDs(tx *gorm.DB, eventIDs []string) error {
	return r.getDB(tx).
		Where("event_id IN ?", eventIDs).
		Delete(&model.Reaction{}).Error
}
