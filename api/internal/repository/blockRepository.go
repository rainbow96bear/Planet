package repository

import (
	"planet/internal/dto"
	"planet/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type BlockRepository interface {
	// Create는 이미 차단했으면 아무것도 하지 않는다.
	Create(tx *gorm.DB, blockerID, blockedID string) error
	Delete(blockerID, blockedID string) error
	Exists(tx *gorm.DB, blockerID, blockedID string) (bool, error)
	FindBlocked(blockerID string, limit int) ([]*dto.BlockedUserResponse, error)
	// LockPair는 두 사람의 관계를 바꾸는 작업을 한 번에 하나씩 하게 한다.
	// 차단하는 순간 상대가 보낸 Orbit이 뒤늦게 저장되는 일을 막는다.
	LockPair(tx *gorm.DB, a, b string) error
}

type blockRepository struct {
	db *gorm.DB
}

func NewBlockRepository(db *gorm.DB) BlockRepository {
	return &blockRepository{db: db}
}

func (r *blockRepository) getDB(tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db
}

func (r *blockRepository) Create(tx *gorm.DB, blockerID, blockedID string) error {
	return r.getDB(tx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&model.Block{BlockerID: blockerID, BlockedID: blockedID}).Error
}

func (r *blockRepository) Delete(blockerID, blockedID string) error {
	return r.db.
		Where("blocker_id = ? AND blocked_id = ?", blockerID, blockedID).
		Delete(&model.Block{}).Error
}

func (r *blockRepository) Exists(tx *gorm.DB, blockerID, blockedID string) (bool, error) {
	var count int64
	err := r.getDB(tx).Model(&model.Block{}).
		Where("blocker_id = ? AND blocked_id = ?", blockerID, blockedID).
		Count(&count).Error
	return count > 0, err
}

func (r *blockRepository) FindBlocked(blockerID string, limit int) ([]*dto.BlockedUserResponse, error) {
	result := []*dto.BlockedUserResponse{}
	err := r.db.
		Table("blocks b").
		Select("u.id AS user_id, u.username, u.nickname, u.profile_image, b.created_at").
		Joins("JOIN users u ON u.id = b.blocked_id AND u.deleted_at IS NULL").
		Where("b.blocker_id = ?", blockerID).
		Order("b.created_at DESC").
		Limit(limit).
		Scan(&result).Error
	return result, err
}

func (r *blockRepository) LockPair(tx *gorm.DB, a, b string) error {
	// 항상 같은 순서로 잠가 서로를 기다리는 교착을 막는다.
	return tx.Exec("SELECT 1 FROM users WHERE id IN (?, ?) ORDER BY id FOR NO KEY UPDATE", a, b).Error
}
