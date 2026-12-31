package repository

import (
	"context"
	"database/sql"
	"planet/internal/model"
	"strings"
	"time"

	"gorm.io/gorm"
)

type UserRepository interface {
	CreateUser(ctx context.Context, tx *gorm.DB, u *model.User) error
	IsUsernameExists(ctx context.Context, username string) (bool, error)
	FindByUsername(ctx context.Context, username string) (model.User, error)
	FindByProviderInfo(ctx context.Context, provider, providerID string) (*model.User, error)
	FindByUserId(ctx context.Context, userid string) (model.User, error)
	UpdateProfile(ctx context.Context, tx *gorm.DB, u *model.User) error
	UpdateOrbitApproval(ctx context.Context, tx *gorm.DB, userID string, enabled bool) error
	UpdateProfileImage(ctx context.Context, tx *gorm.DB, userID string, avatarURL string) error
	// UpdatePushSettings는 받은 컬럼만 바꾼다. 예: {"push_orbit": false}
	UpdatePushSettings(ctx context.Context, userID string, columns map[string]any) error
	// SearchByKeyword는 정지된 사람과 viewerID와 차단 관계인 사람을 빼고 찾는다. 비로그인이면 빈 문자열이다.
	SearchByKeyword(ctx context.Context, q, viewerID string) ([]*model.User, error)
	UpdateLastLogin(ctx context.Context, userID string, loginAt time.Time) error
	// DeleteAccount는 사용자와 그 사람이 남긴 모든 데이터를 지운다. 되돌릴 수 없다.
	DeleteAccount(ctx context.Context, tx *gorm.DB, userID string) error
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) getDB(ctx context.Context, tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db.WithContext(ctx)
}

func (r *userRepository) CreateUser(ctx context.Context, tx *gorm.DB, u *model.User) error {
	return r.getDB(ctx, tx).Create(u).Error
}

func (r *userRepository) IsUsernameExists(ctx context.Context, username string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.User{}).Where("username = ?", username).Count(&count).Error
	return count > 0, err
}

func (r *userRepository) FindByUsername(ctx context.Context, username string) (model.User, error) {
	var user model.User
	if err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error; err != nil {
		return model.User{}, err
	}
	return user, nil
}

func (r *userRepository) FindByProviderInfo(ctx context.Context, provider, providerID string) (*model.User, error) {
	var user model.User
	if err := r.db.WithContext(ctx).Where("provider = ? AND provider_id = ?", provider, providerID).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByUserId(ctx context.Context, userid string) (model.User, error) {
	var user model.User
	if err := r.db.WithContext(ctx).Where("id = ?", userid).First(&user).Error; err != nil {
		return model.User{}, err
	}
	return user, nil
}

func (r *userRepository) UpdateProfile(ctx context.Context, tx *gorm.DB, u *model.User) error {
	return r.getDB(ctx, tx).Model(u).Updates(model.User{
		Nickname: u.Nickname,
	}).Error
}

// UpdateOrbitApproval은 단일 컬럼 Update를 사용한다 (구조체 Updates는 false를 무시한다).
func (r *userRepository) UpdateOrbitApproval(ctx context.Context, tx *gorm.DB, userID string, enabled bool) error {
	return r.getDB(ctx, tx).Model(&model.User{}).
		Where("id = ?", userID).
		Update("orbit_approval", enabled).
		Error
}

// UpdateProfileImage는 map을 사용해 명시적으로 필드를 지정한다.
// 구조체 기반 Updates는 zero value(빈 문자열 등)를 무시하므로,
// 프로필 이미지 삭제(빈 문자열로 되돌리기) 시 반드시 map 또는 Select를 써야 한다.
func (r *userRepository) UpdateProfileImage(ctx context.Context, tx *gorm.DB, userID string, profileImageURL string) error {
	return r.getDB(ctx, tx).Model(&model.User{}).
		Where("id = ?", userID).
		Update("profile_image", profileImageURL).
		Error
}

func (r *userRepository) UpdatePushSettings(ctx context.Context, userID string, columns map[string]any) error {
	return r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", userID).Updates(columns).Error
}

func (r *userRepository) UpdateLastLogin(ctx context.Context, userID string, loginAt time.Time) error {
	return r.db.WithContext(ctx).
		Model(&model.User{}).
		Where("id = ?", userID).
		Update("last_login_at", loginAt).
		Error
}

func (r *userRepository) DeleteAccount(ctx context.Context, tx *gorm.DB, userID string) error {
	// 사용자 행을 먼저 잠가, 지우는 동안 새 일정이 추가되지 않게 한다.
	// 새 테이블이 사용자나 일정을 참조하면 여기에도 추가해야 한다.
	const userEvents = "SELECT id FROM events WHERE user_id = @id"
	for _, query := range []string{
		"SELECT 1 FROM users WHERE id = @id FOR UPDATE",
		"DELETE FROM sessions WHERE user_id = @id",
		"DELETE FROM push_subscriptions WHERE user_id = @id",
		"DELETE FROM orbits WHERE orbiter_id = @id OR orbited_id = @id",
		"DELETE FROM blocks WHERE blocker_id = @id OR blocked_id = @id",
		"DELETE FROM reports WHERE reporter_id = @id OR target_user_id = @id",
		"DELETE FROM notifications WHERE receiver_id = @id OR actor_id = @id OR target_id IN (" + userEvents + ")",
		"DELETE FROM reactions WHERE user_id = @id OR event_id IN (" + userEvents + ")",
		"DELETE FROM feeds WHERE actor_id = @id OR event_id IN (" + userEvents + ")",
		"DELETE FROM events WHERE user_id = @id",
		"DELETE FROM users WHERE id = @id",
	} {
		if err := r.getDB(ctx, tx).Exec(query, sql.Named("id", userID)).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *userRepository) SearchByKeyword(ctx context.Context, q, viewerID string) ([]*model.User, error) {
	var users []*model.User
	keyword := "%" + escapeLikeWildcards(q) + "%"
	if err := r.db.WithContext(ctx).
		Where("username LIKE ? OR nickname LIKE ?", keyword, keyword).
		Where("user_status = ?", model.UserStatusActive).
		Where(notBlocked("users.id"), sql.Named("viewer", nullableID(viewerID))).
		Limit(20).
		Find(&users).Error; err != nil {
		return nil, err
	}

	return users, nil
}

// escapeLikeWildcards는 LIKE 패턴에서 특수 취급되는 %, _ 문자를 이스케이프한다.
// 사용자가 검색어에 %나 _를 입력했을 때 의도치 않은 와일드카드로 해석되는 것을 방지한다.
func escapeLikeWildcards(s string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(s)
}
