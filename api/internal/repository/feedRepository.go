package repository

import (
	"context"
	"planet/internal/dto"
	"planet/internal/model"

	"gorm.io/gorm"
)

type FeedRepository interface {
	Create(ctx context.Context, tx *gorm.DB, feed *model.Feed) error
	DeleteByActorAndEvent(ctx context.Context, tx *gorm.DB, actorID, eventID string, feedType model.FeedType) error
	DeleteByEventIDs(ctx context.Context, tx *gorm.DB, eventIDs []string) error
	FindFeed(ctx context.Context, userID string, page dto.PageQuery, limit int) ([]*dto.GetFeedResponse, error)
	FindExploreFeed(ctx context.Context, userID string, page dto.PageQuery, limit int) ([]*dto.GetFeedResponse, error)
}

type feedRepository struct {
	db *gorm.DB
}

func NewFeedRepository(db *gorm.DB) FeedRepository {
	return &feedRepository{db: db}
}

func (r *feedRepository) getDB(ctx context.Context, tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db.WithContext(ctx)
}

func (r *feedRepository) Create(ctx context.Context, tx *gorm.DB, feed *model.Feed) error {
	return r.getDB(ctx, tx).Create(feed).Error
}

func (r *feedRepository) DeleteByActorAndEvent(ctx context.Context, tx *gorm.DB, actorID, eventID string, feedType model.FeedType) error {
	return r.getDB(ctx, tx).
		Where("actor_id = ? AND event_id = ? AND type = ?", actorID, eventID, feedType).
		Delete(&model.Feed{}).Error
}

func (r *feedRepository) DeleteByEventIDs(ctx context.Context, tx *gorm.DB, eventIDs []string) error {
	return r.getDB(ctx, tx).
		Where("event_id IN ?", eventIDs).
		Delete(&model.Feed{}).Error
}

func (r *feedRepository) FindFeed(ctx context.Context, userID string, page dto.PageQuery, limit int) ([]*dto.GetFeedResponse, error) {
	visible, viewer := visibleTo("e", userID)
	return r.find(ctx, userID, page, limit, r.db.WithContext(ctx).
		Where("f.actor_id IN (?)",
			r.db.WithContext(ctx).Table("orbits").
				Select("orbited_id").
				Where("orbiter_id = ? AND status = ?", userID, model.OrbitStatusAccepted),
		).
		Where(visible, viewer))
}

func (r *feedRepository) FindExploreFeed(ctx context.Context, userID string, page dto.PageQuery, limit int) ([]*dto.GetFeedResponse, error) {
	public, viewer := publicTo("e", userID)
	return r.find(ctx, userID, page, limit, r.db.WithContext(ctx).Where(public, viewer))
}

// find는 condition에 맞는 활동을 반응 수와 함께 최신순으로 찾는다.
// 보여줄 것을 먼저 고른 뒤 그것의 반응만 센다. 전체의 반응을 세고 나서 고르면 활동이 쌓일수록 느려진다.
func (r *feedRepository) find(ctx context.Context, userID string, page dto.PageQuery, limit int, condition *gorm.DB) ([]*dto.GetFeedResponse, error) {
	shown := newestFirst(r.db.WithContext(ctx).
		Table("feeds f").
		Select(`
			f.id, f.actor_id, f.type, f.event_id, f.created_at,
			u.username, u.nickname, u.profile_image,
			e.title, e.start_at
		`).
		Joins("JOIN users u ON u.id = f.actor_id AND u.deleted_at IS NULL").
		Joins("JOIN events e ON e.id = f.event_id AND e.deleted_at IS NULL").
		Where(condition), "f", page, limit)

	viewerID := nullableID(userID) // 비로그인이면 NULL
	result := []*dto.GetFeedResponse{}
	err := r.db.WithContext(ctx).
		Table("(?) s", shown).
		Select(`
			s.id            AS feed_id,
			s.actor_id,
			s.username      AS actor_username,
			s.nickname      AS actor_nickname,
			s.profile_image AS actor_profile_image,
			s.type,
			s.event_id,
			s.title         AS event_title,
			s.start_at      AS event_start_at,
			c.like_count,
			c.cheer_count,
			c.is_liked,
			c.is_cheered,
			s.created_at
		`).
		Joins(`CROSS JOIN LATERAL (
			SELECT
				COUNT(*) FILTER (WHERE r.type = 'like')                            AS like_count,
				COUNT(*) FILTER (WHERE r.type = 'cheer')                           AS cheer_count,
				COALESCE(BOOL_OR(r.type = 'like'  AND r.user_id = ?), false) AS is_liked,
				COALESCE(BOOL_OR(r.type = 'cheer' AND r.user_id = ?), false) AS is_cheered
			FROM reactions r WHERE r.event_id = s.event_id
		) c`, viewerID, viewerID).
		Order("s.created_at DESC, s.id DESC").
		Scan(&result).Error
	return result, err
}
