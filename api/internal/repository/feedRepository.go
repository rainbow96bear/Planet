package repository

import (
	"database/sql"
	"planet/internal/dto"
	"planet/internal/model"

	"gorm.io/gorm"
)

type FeedRepository interface {
	Create(tx *gorm.DB, feed *model.Feed) error
	DeleteByActorAndEvent(tx *gorm.DB, actorID, eventID string, feedType model.FeedType) error
	DeleteByEventIDs(tx *gorm.DB, eventIDs []string) error
	FindFeed(userID string, limit int) ([]*dto.GetFeedResponse, error)
	FindExploreFeed(userID string, limit int) ([]*dto.GetFeedResponse, error)
}

type feedRepository struct {
	db *gorm.DB
}

func NewFeedRepository(db *gorm.DB) FeedRepository {
	return &feedRepository{db: db}
}

func (r *feedRepository) getDB(tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db
}

func (r *feedRepository) Create(tx *gorm.DB, feed *model.Feed) error {
	return r.getDB(tx).Create(feed).Error
}

func (r *feedRepository) DeleteByActorAndEvent(tx *gorm.DB, actorID, eventID string, feedType model.FeedType) error {
	return r.getDB(tx).
		Where("actor_id = ? AND event_id = ? AND type = ?", actorID, eventID, feedType).
		Delete(&model.Feed{}).Error
}

func (r *feedRepository) DeleteByEventIDs(tx *gorm.DB, eventIDs []string) error {
	return r.getDB(tx).
		Where("event_id IN ?", eventIDs).
		Delete(&model.Feed{}).Error
}

func (r *feedRepository) FindFeed(userID string, limit int) ([]*dto.GetFeedResponse, error) {
	var result []*dto.GetFeedResponse

	visible, viewer := visibleTo("e", userID)
	err := r.db.
		Table("feeds f").
		Select(`
			f.id                                                AS feed_id,
			f.actor_id,
			u.username                                          AS actor_username,
			u.nickname                                          AS actor_nickname,
			u.profile_image                                     AS actor_profile_image,
			f.type,
			f.event_id,
			e.title                                             AS event_title,
			e.start_at                                          AS event_start_at,
			COUNT(r.id) FILTER (WHERE r.type = 'like')          AS like_count,
			COUNT(r.id) FILTER (WHERE r.type = 'cheer')         AS cheer_count,
			BOOL_OR(r.type = 'like'  AND r.user_id = ?)         AS is_liked,
			BOOL_OR(r.type = 'cheer' AND r.user_id = ?)         AS is_cheered,
			f.created_at
		`, userID, userID).
		Joins("JOIN users u ON u.id = f.actor_id AND u.deleted_at IS NULL").
		Joins("JOIN events e ON e.id = f.event_id AND e.deleted_at IS NULL").
		Joins("LEFT JOIN reactions r ON r.event_id = f.event_id").
		Where("f.actor_id IN (?)",
			r.db.Table("orbits").
				Select("orbited_id").
				Where("orbiter_id = ? AND status = ?", userID, model.OrbitStatusAccepted),
		).
		Where(visible, viewer).
		Group("f.id, f.actor_id, u.username, u.nickname, u.profile_image, f.type, f.event_id, e.title, e.start_at, f.created_at").
		Order("f.created_at DESC").
		Limit(limit).
		Scan(&result).Error

	return result, err
}

func (r *feedRepository) FindExploreFeed(userID string, limit int) ([]*dto.GetFeedResponse, error) {
	var result []*dto.GetFeedResponse

	viewerID := nullableID(userID) // 비로그인이면 NULL

	err := r.db.
		Table("feeds f").
		Select(`
			f.id                                                AS feed_id,
			f.actor_id,
			u.username                                          AS actor_username,
			u.nickname                                          AS actor_nickname,
			u.profile_image                                     AS actor_profile_image,
			f.type,
			f.event_id,
			e.title                                             AS event_title,
			e.start_at                                          AS event_start_at,
			COUNT(r.id) FILTER (WHERE r.type = 'like')          AS like_count,
			COUNT(r.id) FILTER (WHERE r.type = 'cheer')         AS cheer_count,
			COALESCE(BOOL_OR(r.type = 'like'  AND r.user_id = ?), false) AS is_liked,
			COALESCE(BOOL_OR(r.type = 'cheer' AND r.user_id = ?), false) AS is_cheered,
			f.created_at
		`, viewerID, viewerID).
		Joins("JOIN users u ON u.id = f.actor_id AND u.deleted_at IS NULL").
		Joins("JOIN events e ON e.id = f.event_id AND e.deleted_at IS NULL").
		Joins("LEFT JOIN reactions r ON r.event_id = f.event_id").
		Where("e.visibility = ?", model.VisibilityPublic).
		Where(notBlocked("e.user_id"), sql.Named("viewer", viewerID)).
		Group("f.id, f.actor_id, u.username, u.nickname, u.profile_image, f.type, f.event_id, e.title, e.start_at, f.created_at").
		Order("f.created_at DESC").
		Limit(limit).
		Scan(&result).Error

	return result, err
}
