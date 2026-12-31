package repository

import (
	"context"
	"errors"
	"planet/internal/dto"
	"planet/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type OrbitRepository interface {
	// Create는 관계를 만든다. 이미 있으면 바꾸지 않고 false를 반환한다.
	Create(ctx context.Context, tx *gorm.DB, o *model.Orbit) (created bool, err error)
	// Accept는 대기 중인 요청을 수락한다. 대기 중인 요청이 없으면 false를 반환한다.
	Accept(ctx context.Context, tx *gorm.DB, orbiterID, orbitedID string) (accepted bool, err error)
	// AcceptAll은 orbitedID가 받은 요청을 모두 수락한다.
	AcceptAll(ctx context.Context, tx *gorm.DB, orbitedID string) error
	Delete(ctx context.Context, tx *gorm.DB, orbiterID, orbitedID string) error
	GetStatus(ctx context.Context, tx *gorm.DB, orbiterID, orbitedID string) (model.OrbitStatus, error)
	// FindOrbiters는 orbitedID를 Orbit했거나 요청을 보낸 사람을 찾는다.
	FindOrbiters(ctx context.Context, orbitedID string, status model.OrbitStatus, limit int) ([]*dto.OrbitUserResponse, error)
	// FindOrbiting은 orbiterID가 Orbit했거나 요청을 보낸 사람을 찾는다.
	FindOrbiting(ctx context.Context, orbiterID string, status model.OrbitStatus, limit int) ([]*dto.OrbitUserResponse, error)
	// AcceptedAmong은 userIDs 중 orbiterID가 Orbit한 사람을 찾는다.
	AcceptedAmong(ctx context.Context, orbiterID string, userIDs []string) (map[string]bool, error)
	// OrbitingNicknames는 orbiterID가 Orbit한 사람의 닉네임을 먼저 Orbit한 순서로 준다.
	OrbitingNicknames(ctx context.Context, orbiterID string, limit int) ([]string, error)
	CountGravity(ctx context.Context, userID string) (int64, error)
	CountOrbit(ctx context.Context, userID string) (int64, error)
}

type orbitRepository struct {
	db *gorm.DB
}

func NewOrbitRepository(db *gorm.DB) OrbitRepository {
	return &orbitRepository{db: db}
}

func (r *orbitRepository) getDB(ctx context.Context, tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db.WithContext(ctx)
}

func (r *orbitRepository) Create(ctx context.Context, tx *gorm.DB, o *model.Orbit) (bool, error) {
	res := r.getDB(ctx, tx).Clauses(clause.OnConflict{DoNothing: true}).Create(o)
	return res.RowsAffected > 0, res.Error
}

func (r *orbitRepository) Accept(ctx context.Context, tx *gorm.DB, orbiterID, orbitedID string) (bool, error) {
	res := r.getDB(ctx, tx).Model(&model.Orbit{}).
		Where("orbiter_id = ? AND orbited_id = ? AND status = ?", orbiterID, orbitedID, model.OrbitStatusPending).
		Update("status", model.OrbitStatusAccepted)
	return res.RowsAffected > 0, res.Error
}

func (r *orbitRepository) AcceptAll(ctx context.Context, tx *gorm.DB, orbitedID string) error {
	return r.getDB(ctx, tx).Model(&model.Orbit{}).
		Where("orbited_id = ? AND status = ?", orbitedID, model.OrbitStatusPending).
		Update("status", model.OrbitStatusAccepted).Error
}

func (r *orbitRepository) Delete(ctx context.Context, tx *gorm.DB, orbiterID, orbitedID string) error {
	return r.getDB(ctx, tx).
		Where("orbiter_id = ? AND orbited_id = ?", orbiterID, orbitedID).
		Delete(&model.Orbit{}).Error
}

func (r *orbitRepository) GetStatus(ctx context.Context, tx *gorm.DB, orbiterID, orbitedID string) (model.OrbitStatus, error) {
	var orbit model.Orbit
	err := r.getDB(ctx, tx).
		Where("orbiter_id = ? AND orbited_id = ?", orbiterID, orbitedID).
		First(&orbit).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.OrbitStatusNone, nil
	}
	return orbit.Status, err
}

func (r *orbitRepository) FindOrbiters(ctx context.Context, orbitedID string, status model.OrbitStatus, limit int) ([]*dto.OrbitUserResponse, error) {
	return r.findUsers(ctx, "orbiter_id", "orbited_id", orbitedID, status, limit)
}

func (r *orbitRepository) FindOrbiting(ctx context.Context, orbiterID string, status model.OrbitStatus, limit int) ([]*dto.OrbitUserResponse, error) {
	return r.findUsers(ctx, "orbited_id", "orbiter_id", orbiterID, status, limit)
}

// findUsers는 mine 쪽이 userID인 관계에서 other 쪽 사용자를 찾는다. mine과 other는 컬럼 이름이다.
func (r *orbitRepository) findUsers(ctx context.Context, other, mine, userID string, status model.OrbitStatus, limit int) ([]*dto.OrbitUserResponse, error) {
	result := []*dto.OrbitUserResponse{}
	err := r.db.WithContext(ctx).
		Table("orbits o").
		Select("u.id AS user_id, u.username, u.nickname, u.profile_image, o.created_at").
		Joins("JOIN users u ON u.id = o."+other+" AND u.deleted_at IS NULL").
		Where("o."+mine+" = ? AND o.status = ?", userID, status).
		Order("o.created_at DESC").
		Limit(limit).
		Scan(&result).Error
	return result, err
}

func (r *orbitRepository) AcceptedAmong(ctx context.Context, orbiterID string, userIDs []string) (map[string]bool, error) {
	var ids []string
	err := r.db.WithContext(ctx).Model(&model.Orbit{}).
		Where("orbiter_id = ? AND orbited_id IN ? AND status = ?", orbiterID, userIDs, model.OrbitStatusAccepted).
		Pluck("orbited_id", &ids).Error
	found := make(map[string]bool, len(ids))
	for _, id := range ids {
		found[id] = true
	}
	return found, err
}

func (r *orbitRepository) OrbitingNicknames(ctx context.Context, orbiterID string, limit int) ([]string, error) {
	names := []string{}
	err := r.db.WithContext(ctx).
		Table("orbits o").
		Joins("JOIN users u ON u.id = o.orbited_id AND u.deleted_at IS NULL").
		Where("o.orbiter_id = ? AND o.status = ?", orbiterID, model.OrbitStatusAccepted).
		Order("o.created_at, o.id").
		Limit(limit).
		Pluck("u.nickname", &names).Error
	return names, err
}

// CountGravity는 userID에게 이끌려온(=팔로우하는) 사람 수를 센다.
func (r *orbitRepository) CountGravity(ctx context.Context, userID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Orbit{}).
		Where("orbited_id = ? AND status = ?", userID, model.OrbitStatusAccepted).
		Count(&count).Error
	return count, err
}

// CountOrbit은 userID가 궤도를 돌고 있는(=팔로우하는) 대상 수를 센다.
func (r *orbitRepository) CountOrbit(ctx context.Context, userID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Orbit{}).
		Where("orbiter_id = ? AND status = ?", userID, model.OrbitStatusAccepted).
		Count(&count).Error
	return count, err
}
