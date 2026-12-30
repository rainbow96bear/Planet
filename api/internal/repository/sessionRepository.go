package repository

import (
	"planet/internal/model"
	"time"

	"gorm.io/gorm"
)

type SessionRepository interface {
	Create(s *model.Session) error
	// FindActive는 만료되지 않은 세션을 찾는다.
	FindActive(tokenHash string) (*model.Session, error)
	Extend(id string, expiresAt time.Time) error
	DeleteByToken(tokenHash string) error
	DeleteByUser(userID string) error
	DeleteExpired(userID string) error
}

type sessionRepository struct {
	db *gorm.DB
}

func NewSessionRepository(db *gorm.DB) SessionRepository {
	return &sessionRepository{db: db}
}

func (r *sessionRepository) Create(s *model.Session) error {
	return r.db.Create(s).Error
}

func (r *sessionRepository) FindActive(tokenHash string) (*model.Session, error) {
	var session model.Session
	if err := r.db.Where("token_hash = ? AND expires_at > ?", tokenHash, time.Now()).First(&session).Error; err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *sessionRepository) Extend(id string, expiresAt time.Time) error {
	return r.db.Model(&model.Session{}).Where("id = ?", id).Update("expires_at", expiresAt).Error
}

func (r *sessionRepository) DeleteByToken(tokenHash string) error {
	return r.db.Where("token_hash = ?", tokenHash).Delete(&model.Session{}).Error
}

func (r *sessionRepository) DeleteByUser(userID string) error {
	return r.db.Where("user_id = ?", userID).Delete(&model.Session{}).Error
}

func (r *sessionRepository) DeleteExpired(userID string) error {
	return r.db.Where("user_id = ? AND expires_at <= ?", userID, time.Now()).Delete(&model.Session{}).Error
}
