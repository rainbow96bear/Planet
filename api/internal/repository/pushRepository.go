package repository

import (
	"context"
	"planet/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 한 사람이 알림을 받을 수 있는 최대 기기 수
const maxPushSubscriptions = 10

type PushRepository interface {
	// Save는 구독을 저장한다. 같은 브라우저에서 다른 계정으로 로그인했다면 새 계정으로 옮긴다.
	Save(ctx context.Context, sub *model.PushSubscription) error
	Delete(ctx context.Context, userID, endpoint string) error
	FindByUserID(ctx context.Context, userID string) ([]*model.PushSubscription, error)
}

type pushRepository struct {
	db *gorm.DB
}

func NewPushRepository(db *gorm.DB) PushRepository {
	return &pushRepository{db: db}
}

func (r *pushRepository) Save(ctx context.Context, sub *model.PushSubscription) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "endpoint"}},
			DoUpdates: clause.AssignmentColumns([]string{"user_id", "p256dh", "auth", "updated_at"}),
		}).Create(sub).Error; err != nil {
			return err
		}
		// 한도를 넘으면 오래 쓰지 않은 기기부터 지운다.
		return tx.Where("user_id = ? AND id NOT IN (?)", sub.UserID,
			tx.Model(&model.PushSubscription{}).Select("id").
				Where("user_id = ?", sub.UserID).
				Order("updated_at DESC").Limit(maxPushSubscriptions),
		).Delete(&model.PushSubscription{}).Error
	})
}

func (r *pushRepository) Delete(ctx context.Context, userID, endpoint string) error {
	return r.db.WithContext(ctx).Where("user_id = ? AND endpoint = ?", userID, endpoint).Delete(&model.PushSubscription{}).Error
}

func (r *pushRepository) FindByUserID(ctx context.Context, userID string) ([]*model.PushSubscription, error) {
	var subs []*model.PushSubscription
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&subs).Error
	return subs, err
}
