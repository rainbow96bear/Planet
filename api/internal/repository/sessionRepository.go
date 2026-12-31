package repository

import (
	"context"
	"planet/internal/model"
	"time"

	"gorm.io/gorm"
)

type SessionRepository interface {
	Create(ctx context.Context, s *model.Session) error
	// FindActive는 만료되지 않은 세션을 찾는다.
	FindActive(ctx context.Context, tokenHash string) (*model.Session, error)
	Extend(ctx context.Context, id string, expiresAt time.Time) error
	DeleteByToken(ctx context.Context, tokenHash string) error
	DeleteByUser(ctx context.Context, userID string) error
	DeleteExpired(ctx context.Context, userID string) error
}

type sessionRepository struct {
	db *gorm.DB
}

func NewSessionRepository(db *gorm.DB) SessionRepository {
	return &sessionRepository{db: db}
}

func (r *sessionRepository) Create(ctx context.Context, s *model.Session) error {
	return r.db.WithContext(ctx).Create(s).Error
}

func (r *sessionRepository) FindActive(ctx context.Context, tokenHash string) (*model.Session, error) {
	var session model.Session
	if err := r.db.WithContext(ctx).Where("token_hash = ? AND expires_at > ?", tokenHash, time.Now()).First(&session).Error; err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *sessionRepository) Extend(ctx context.Context, id string, expiresAt time.Time) error {
	return r.db.WithContext(ctx).Model(&model.Session{}).Where("id = ?", id).Update("expires_at", expiresAt).Error
}

func (r *sessionRepository) DeleteByToken(ctx context.Context, tokenHash string) error {
	return r.db.WithContext(ctx).Where("token_hash = ?", tokenHash).Delete(&model.Session{}).Error
}

func (r *sessionRepository) DeleteByUser(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&model.Session{}).Error
}

func (r *sessionRepository) DeleteExpired(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Where("user_id = ? AND expires_at <= ?", userID, time.Now()).Delete(&model.Session{}).Error
}
