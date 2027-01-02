package repository

import (
	"context"
	"planet/internal/dto"
	"planet/internal/model"
	"time"

	"gorm.io/gorm"
)

type EventRepository interface {
	CreateEvents(ctx context.Context, tx *gorm.DB, events []*model.Event) error
	DeleteEvents(ctx context.Context, tx *gorm.DB, eventIDs []string) error
	UpdateEvent(ctx context.Context, tx *gorm.DB, event *model.Event) error
	// FindFollowing은 같은 반복 일정에서 event와 그 이후를 시간 순서로 찾는다.
	FindFollowing(ctx context.Context, tx *gorm.DB, event *model.Event) ([]*model.Event, error)
	GetEventByID(ctx context.Context, eventId string) (*model.Event, error)
	GetVisibleEvent(ctx context.Context, eventID, viewerID string) (*model.Event, error)
	// HasCopy는 userID가 eventID를 내 일정에 추가해 두었는지 확인한다.
	HasCopy(ctx context.Context, userID, eventID string) (bool, error)
	GetEventsByMonth(ctx context.Context, userid string, year, month int, viewerID string) ([]*model.Event, error)
	GetOrbitEventsByMonth(ctx context.Context, orbiterID string, year, month int) ([]*dto.OrbitEventResponse, error)
	// ClaimDueReminders는 알릴 시각이 된 일정을 꺼내며 RemindAt을 비운다.
	// 서버가 여러 대여도 같은 알림을 두 번 꺼내지 않는다.
	ClaimDueReminders(ctx context.Context, tx *gorm.DB, now time.Time, limit int) ([]*model.Event, error)
	// SetCompletion은 완료 여부를 바꾼다. 이미 같은 값이면 false를 반환한다.
	SetCompletion(ctx context.Context, tx *gorm.DB, eventID string, completed bool) (changed bool, err error)
}

type eventRepository struct {
	db *gorm.DB
}

// kst는 캘린더의 "월" 경계를 정하는 시간대다.
// 한국은 서머타임이 없어 고정 오프셋으로 충분하고, 실행 환경의 tzdata에도 의존하지 않는다.
var kst = time.FixedZone("KST", 9*60*60)

// monthRange는 한국 시간 기준 해당 월의 [시작, 다음 달 시작) 구간을 반환한다.
func monthRange(year, month int) (start, end time.Time) {
	start = time.Date(year, time.Month(month), 1, 0, 0, 0, 0, kst)
	return start, start.AddDate(0, 1, 0)
}

func NewEventRepository(db *gorm.DB) EventRepository {
	return &eventRepository{db: db}
}

func (r *eventRepository) getDB(ctx context.Context, tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db.WithContext(ctx)
}

func (r *eventRepository) CreateEvents(ctx context.Context, tx *gorm.DB, events []*model.Event) error {
	return r.getDB(ctx, tx).CreateInBatches(events, 100).Error
}

func (r *eventRepository) FindFollowing(ctx context.Context, tx *gorm.DB, event *model.Event) ([]*model.Event, error) {
	var events []*model.Event
	err := r.getDB(ctx, tx).
		Where("series_id = ? AND user_id = ? AND start_at >= ?", event.SeriesID, event.UserID, event.StartAt).
		Order("start_at ASC").
		Find(&events).Error
	return events, err
}

// UpdateEvent는 사용자가 화면에서 고치는 값과 알림 시각만 갱신한다.
// UserID/IsCompleted/DeletedAt 등은 이 경로로 바뀌지 않도록 Select로 컬럼을 한정한다.
func (r *eventRepository) UpdateEvent(ctx context.Context, tx *gorm.DB, event *model.Event) error {
	return r.getDB(ctx, tx).Model(&model.Event{}).
		Where("id = ?", event.ID).
		Select("Title", "Description", "Place", "Link", "StartAt", "EndAt", "Visibility", "RemindBefore", "RemindAt").
		Updates(event).Error
}

func (r *eventRepository) DeleteEvents(ctx context.Context, tx *gorm.DB, eventIDs []string) error {
	return r.getDB(ctx, tx).Where("id IN ?", eventIDs).Delete(&model.Event{}).Error
}

func (r *eventRepository) GetEventByID(ctx context.Context, eventId string) (*model.Event, error) {
	var event model.Event
	if err := r.db.WithContext(ctx).Where("id = ?", eventId).First(&event).Error; err != nil {
		return nil, err
	}
	return &event, nil
}

// GetVisibleEvent는 viewerID가 볼 수 있는 일정을 작성자와 함께 반환한다.
// 볼 수 없는 일정은 존재 여부를 알리지 않도록 없는 일정과 같은 오류(ErrRecordNotFound)를 준다.
func (r *eventRepository) GetVisibleEvent(ctx context.Context, eventID, viewerID string) (*model.Event, error) {
	var event model.Event
	visible, viewer := visibleTo("events", viewerID)
	if err := r.db.WithContext(ctx).Preload("User").Where("id = ?", eventID).Where(visible, viewer).First(&event).Error; err != nil {
		return nil, err
	}
	return &event, nil
}

func (r *eventRepository) HasCopy(ctx context.Context, userID, eventID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Event{}).Where("user_id = ? AND copied_from_id = ?", userID, eventID).Count(&count).Error
	return count > 0, err
}

func (r *eventRepository) GetEventsByMonth(ctx context.Context, userid string, year, month int, viewerID string) ([]*model.Event, error) {
	var events []*model.Event

	startDate, endDate := monthRange(year, month)

	visible, viewer := visibleTo("events", viewerID)
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND start_at >= ? AND start_at < ?", userid, startDate, endDate).
		Where(visible, viewer).
		Order("start_at ASC").
		Find(&events).Error; err != nil {
		return nil, err
	}

	return events, nil
}

// GetOrbitEventsByMonth는 orbiterID(요청자)가 Orbit한 사용자들의
// Event 중 볼 수 있는 것만 Calendar 조회 범위(year/month) 내에서 가져온다.
//
// Private Event는 SQL WHERE 절에서 원천적으로 제외된다 — Backend가 Private
// 데이터를 응답에 담아 Frontend로 내려보내는 일 자체가 없다.
//
// feedRepository.FindFeed와 동일하게, orbits 테이블을 서브쿼리로 IN 절에 넣어
// "내가 Orbit한 사람 목록"과 "그 사람들의 Event 조회"를 한 쿼리로 처리한다.
func (r *eventRepository) GetOrbitEventsByMonth(ctx context.Context, orbiterID string, year, month int) ([]*dto.OrbitEventResponse, error) {
	var result []*dto.OrbitEventResponse

	startDate, endDate := monthRange(year, month)

	visible, viewer := visibleTo("t", orbiterID)
	err := r.db.WithContext(ctx).
		Table("events t").
		Select(`
			t.id,
			t.user_id,
			u.nickname      AS nickname,
			u.profile_image AS profile_image,
			t.title,
			t.place,
			t.start_at,
			t.end_at
		`).
		Joins("JOIN users u ON u.id = t.user_id AND u.deleted_at IS NULL").
		Where("t.user_id IN (?)",
			r.db.WithContext(ctx).Table("orbits").
				Select("orbited_id").
				Where("orbiter_id = ? AND status = ?", orbiterID, model.OrbitStatusAccepted),
		).
		Where(visible, viewer).
		Where("t.deleted_at IS NULL").
		Where("t.start_at >= ? AND t.start_at < ?", startDate, endDate).
		Order("t.start_at ASC").
		Scan(&result).Error

	return result, err
}

func (r *eventRepository) ClaimDueReminders(ctx context.Context, tx *gorm.DB, now time.Time, limit int) ([]*model.Event, error) {
	var events []*model.Event
	err := r.getDB(ctx, tx).Raw(`
		UPDATE events SET remind_at = NULL
		WHERE id IN (
			SELECT id FROM events
			WHERE remind_at <= ? AND deleted_at IS NULL
			ORDER BY remind_at
			LIMIT ?
			FOR UPDATE SKIP LOCKED
		)
		RETURNING *`, now, limit).Scan(&events).Error
	return events, err
}

func (r *eventRepository) SetCompletion(ctx context.Context, tx *gorm.DB, eventID string, completed bool) (bool, error) {
	res := r.getDB(ctx, tx).Model(&model.Event{}).
		Where("id = ? AND is_completed <> ?", eventID, completed).
		Update("is_completed", completed)
	return res.RowsAffected > 0, res.Error
}
