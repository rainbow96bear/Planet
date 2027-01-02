package repository

import (
	"context"
	"database/sql"
	"planet/internal/dto"
	"planet/internal/model"
	"slices"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type NotificationRepository interface {
	Upsert(ctx context.Context, tx *gorm.DB, n *model.Notification) error                                                // 추가
	DeleteByActorAndEvent(ctx context.Context, tx *gorm.DB, actorID, eventID string, nType model.NotificationType) error // 추가
	// ReplaceAll은 같은 일정에 대한 이전 알림을 지우고 새로 넣어, 목록 맨 위에 다시 나타나게 한다.
	// 모두 같은 종류의 알림이어야 한다.
	ReplaceAll(ctx context.Context, tx *gorm.DB, list []*model.Notification) error
	// DeleteByEventIDs는 일정에 딸린 알림을 모두 지운다.
	DeleteByEventIDs(ctx context.Context, tx *gorm.DB, eventIDs []string) error
	DeleteOrbit(ctx context.Context, tx *gorm.DB, orbiterID, orbitedID string) error
	// DeleteBetween은 두 사람이 서로에게 만든 알림을 모두 지운다.
	DeleteBetween(ctx context.Context, tx *gorm.DB, a, b string) error
	// FindList는 보낸 사람과 일정까지 합쳐 화면에 보여줄 알림을 최신순으로 찾는다.
	FindList(ctx context.Context, receiverID string, page dto.PageQuery, limit int) ([]*dto.GetNotificationsResponse, error)
	CountUnread(ctx context.Context, receiverID string) (int64, error)
	MarkAllAsRead(ctx context.Context, receiverID string) error
}

type notificationRepository struct {
	db *gorm.DB
}

func NewNotificationRepository(db *gorm.DB) NotificationRepository {
	return &notificationRepository{db: db}
}

func (r *notificationRepository) getDB(ctx context.Context, tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db.WithContext(ctx)
}

func (r *notificationRepository) Upsert(ctx context.Context, tx *gorm.DB, n *model.Notification) error {
	return r.getDB(ctx, tx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "receiver_id"},
				{Name: "actor_id"},
				{Name: "target_id"},
				{Name: "target_type"},
				{Name: "type"},
			},
			DoUpdates: clause.AssignmentColumns([]string{"updated_at", "is_read"}),
		}).
		Create(n).Error
}

func (r *notificationRepository) DeleteByActorAndEvent(ctx context.Context, tx *gorm.DB, actorID, eventID string, nType model.NotificationType) error {
	return r.getDB(ctx, tx).
		Where("actor_id = ? AND target_id = ? AND type = ?", actorID, eventID, nType).
		Delete(&model.Notification{}).Error
}

func (r *notificationRepository) ReplaceAll(ctx context.Context, tx *gorm.DB, list []*model.Notification) error {
	for batch := range slices.Chunk(list, 500) {
		targets := make([]string, len(batch))
		for i, n := range batch {
			targets[i] = n.TargetID
		}
		if err := r.getDB(ctx, tx).Where("target_id IN ? AND type = ?", targets, batch[0].Type).Delete(&model.Notification{}).Error; err != nil {
			return err
		}
		if err := r.getDB(ctx, tx).Create(batch).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *notificationRepository) DeleteByEventIDs(ctx context.Context, tx *gorm.DB, eventIDs []string) error {
	return r.getDB(ctx, tx).
		Where("target_id IN ? AND target_type = ?", eventIDs, model.NotificationTargetTypeEvent).
		Delete(&model.Notification{}).Error
}

// DeleteOrbit은 두 사람 사이의 Orbit 알림(요청·시작·수락)만 지운다.
func (r *notificationRepository) DeleteOrbit(ctx context.Context, tx *gorm.DB, orbiterID, orbitedID string) error {
	return r.getDB(ctx, tx).
		Where("(receiver_id = ? AND actor_id = ? AND type IN ?) OR (receiver_id = ? AND actor_id = ? AND type = ?)",
			orbitedID, orbiterID, []model.NotificationType{model.NotificationTypeOrbitEntered, model.NotificationTypeOrbitRequested},
			orbiterID, orbitedID, model.NotificationTypeOrbitAccepted).
		Delete(&model.Notification{}).Error
}

func (r *notificationRepository) DeleteBetween(ctx context.Context, tx *gorm.DB, a, b string) error {
	return r.getDB(ctx, tx).
		Where("(receiver_id = ? AND actor_id = ?) OR (receiver_id = ? AND actor_id = ?)", a, b, b, a).
		Delete(&model.Notification{}).Error
}

func (r *notificationRepository) FindList(ctx context.Context, receiverID string, page dto.PageQuery, limit int) ([]*dto.GetNotificationsResponse, error) {
	// 일정 이름을 함께 보여주는 알림. 모두 받는 사람의 일정이라 이름을 보여줘도 된다. 지운 일정의 알림은 뺀다.
	inCalendar := []model.NotificationType{model.NotificationTypeEventReminder, model.NotificationTypeEventChanged, model.NotificationTypeEventCanceled}
	mine := sql.Named("mine", append([]model.NotificationType{model.NotificationTypeEventHidden, model.NotificationTypeEventGoing}, inCalendar...))
	timed := sql.Named("timed", inCalendar)

	result := []*dto.GetNotificationsResponse{}
	err := newestFirst(r.db.WithContext(ctx).
		Table("notifications n").
		Select(`
			n.id, n.actor_id, n.type, n.is_read, n.created_at,
			u.username      AS actor_username,
			u.nickname      AS actor_nickname,
			u.profile_image AS actor_profile_image,
			CASE WHEN n.target_type = 'event' THEN n.target_id::text ELSE '' END AS event_id,
			COALESCE(e.title, '') AS event_title,
			CASE WHEN n.type IN @timed THEN e.start_at END AS event_start_at,
			CASE WHEN n.type IN @timed THEN e.end_at END   AS event_end_at
		`, timed).
		Joins("JOIN users u ON u.id = n.actor_id AND u.deleted_at IS NULL").
		Joins("LEFT JOIN events e ON n.type IN @mine AND e.id = n.target_id AND e.deleted_at IS NULL", mine).
		Where("n.receiver_id = ?", receiverID).
		Where("n.type NOT IN @mine OR e.id IS NOT NULL", mine), "n", page, limit).
		Scan(&result).Error
	return result, err
}

func (r *notificationRepository) CountUnread(ctx context.Context, receiverID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Notification{}).
		Where("receiver_id = ? AND is_read = ?", receiverID, false).
		Count(&count).Error
	return count, err
}

func (r *notificationRepository) MarkAllAsRead(ctx context.Context, receiverID string) error {
	return r.db.WithContext(ctx).Model(&model.Notification{}).
		Where("receiver_id = ? AND is_read = ?", receiverID, false).
		Update("is_read", true).Error
}
