package repository

import (
	"context"
	"database/sql"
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
	// FindCopy는 userID가 eventID를 추가해 둔 내 일정을 찾는다. 없으면 nil이다.
	FindCopy(ctx context.Context, userID, eventID string) (*model.Event, error)
	// SetGoing은 추가해 둔 일정의 참여 표시를 바꾼다. 이미 같은 값이면 false를 반환한다.
	SetGoing(ctx context.Context, tx *gorm.DB, userID, eventID string, going bool) (changed bool, err error)
	CountGoing(ctx context.Context, eventID string) (int64, error)
	// FindGoing은 가는 사람 중 viewerID가 볼 수 있는 사람을 찾는다.
	FindGoing(ctx context.Context, event *model.Event, viewerID string, limit int) ([]*dto.EventAttendee, error)
	// SyncCopies는 일정의 시간과 장소가 바뀌었을 때, 그 일정을 추가한 사람들의 일정도 맞춘다.
	SyncCopies(ctx context.Context, tx *gorm.DB, before, after *model.Event, now time.Time) ([]EventCopy, error)
	// CancelCopies는 지울 일정을 추가한 사람들의 일정에 취소됐다고 표시한다.
	CancelCopies(ctx context.Context, tx *gorm.DB, eventIDs []string, now time.Time) ([]EventCopy, error)
	GetEventsByMonth(ctx context.Context, userid string, year, month int, viewerID string) ([]*model.Event, error)
	GetOrbitEventsByMonth(ctx context.Context, orbiterID string, year, month int) ([]*dto.OrbitEventResponse, error)
	// ClaimDueReminders는 알릴 시각이 된 일정을 꺼내며 RemindAt을 비운다.
	// 서버가 여러 대여도 같은 알림을 두 번 꺼내지 않는다.
	ClaimDueReminders(ctx context.Context, tx *gorm.DB, now time.Time, limit int) ([]*model.Event, error)
	// SetCompletion은 완료 여부를 바꾼다. 이미 같은 값이면 false를 반환한다.
	SetCompletion(ctx context.Context, tx *gorm.DB, eventID string, completed bool) (changed bool, err error)
}

// EventCopy는 함께 바뀐, 다른 사람의 일정이다.
type EventCopy struct {
	ID       string
	UserID   string
	SourceID string // 원래 일정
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

func (r *eventRepository) FindCopy(ctx context.Context, userID, eventID string) (*model.Event, error) {
	var copies []*model.Event
	err := r.db.WithContext(ctx).Where("user_id = ? AND copied_from_id = ?", userID, eventID).Limit(1).Find(&copies).Error
	if err != nil || len(copies) == 0 {
		return nil, err
	}
	return copies[0], nil
}

func (r *eventRepository) SetGoing(ctx context.Context, tx *gorm.DB, userID, eventID string, going bool) (bool, error) {
	res := r.getDB(ctx, tx).Model(&model.Event{}).
		Where("user_id = ? AND copied_from_id = ? AND going <> ?", userID, eventID, going).
		Update("going", going)
	return res.RowsAffected > 0, res.Error
}

// going은 eventID에 간다고 한, 정지되지 않은 사람들이다.
func (r *eventRepository) going(ctx context.Context, eventID string) *gorm.DB {
	return r.db.WithContext(ctx).
		Table("events c").
		Joins("JOIN users u ON u.id = c.user_id AND u.deleted_at IS NULL AND u.user_status = 'active'").
		Where("c.copied_from_id = ? AND c.going AND c.deleted_at IS NULL", eventID)
}

func (r *eventRepository) CountGoing(ctx context.Context, eventID string) (int64, error) {
	var count int64
	err := r.going(ctx, eventID).Count(&count).Error
	return count, err
}

func (r *eventRepository) FindGoing(ctx context.Context, event *model.Event, viewerID string, limit int) ([]*dto.EventAttendee, error) {
	people := []*dto.EventAttendee{}
	if viewerID == "" {
		return people, nil
	}
	viewer := sql.Named("viewer", viewerID)
	q := r.going(ctx, event.ID).
		Select("u.username, u.nickname, u.profile_image").
		Where("u.id <> @viewer AND "+notBlocked("u.id"), viewer)
	// 누가 어디에 가는지는 민감하므로, 모르는 사람에게는 이름을 보여주지 않는다.
	if event.UserID != viewerID {
		q = q.Where("EXISTS (SELECT 1 FROM orbits o WHERE o.orbiter_id = @viewer AND o.orbited_id = u.id AND o.status = 'accepted')", viewer)
	}
	err := q.Order("c.created_at").Limit(limit).Scan(&people).Error
	return people, err
}

func (r *eventRepository) SyncCopies(ctx context.Context, tx *gorm.DB, before, after *model.Event, now time.Time) ([]EventCopy, error) {
	// 추가한 사람이 직접 고친 항목은 그대로 둔다. 원래 일정과 같던 항목만 따라간다.
	// 이제 원래 일정을 볼 수 없는 사람에게는 바뀐 내용을 알리지 않는다.
	const sameTime = "c.start_at = @oldStart AND c.end_at = @oldEnd"
	// 음수는 종일 일정의 당일 오전 9시다. 시간이 정해지면 시작한 뒤에 울리게 되므로 10분 전으로 바꾼다.
	const remindBefore = "CASE WHEN c.remind_before < 0 AND NOT @allDay THEN 10 ELSE c.remind_before END"
	var copies []EventCopy
	err := r.getDB(ctx, tx).Raw(`
		UPDATE events c SET
			start_at  = CASE WHEN `+sameTime+` THEN @newStart ELSE c.start_at END,
			end_at    = CASE WHEN `+sameTime+` THEN @newEnd ELSE c.end_at END,
			place     = CASE WHEN c.place = @oldPlace THEN @newPlace ELSE c.place END,
			remind_before = CASE WHEN `+sameTime+` THEN `+remindBefore+` ELSE c.remind_before END,
			remind_at = CASE
				WHEN NOT (`+sameTime+`) THEN c.remind_at
				WHEN CAST(@newStart AS timestamptz) - (`+remindBefore+`) * INTERVAL '1 minute' > @now
					THEN CAST(@newStart AS timestamptz) - (`+remindBefore+`) * INTERVAL '1 minute'
			END,
			updated_at = @now
		FROM events src
		WHERE src.id = @id AND c.copied_from_id = src.id
			AND c.deleted_at IS NULL AND c.canceled_at IS NULL
			AND `+visibleToColumn("src", "c.user_id")+`
		RETURNING c.id, c.user_id, src.id AS source_id`,
		sql.Named("id", after.ID), sql.Named("now", now),
		sql.Named("oldStart", before.StartAt), sql.Named("oldEnd", before.EndAt), sql.Named("oldPlace", before.Place),
		sql.Named("newStart", after.StartAt), sql.Named("newEnd", after.EndAt), sql.Named("newPlace", after.Place),
		sql.Named("allDay", after.EndAt.Sub(after.StartAt) >= 24*time.Hour-time.Minute),
	).Scan(&copies).Error
	return copies, err
}

func (r *eventRepository) CancelCopies(ctx context.Context, tx *gorm.DB, eventIDs []string, now time.Time) ([]EventCopy, error) {
	// 이미 끝난 일정은 지워도 취소가 아니다.
	var copies []EventCopy
	err := r.getDB(ctx, tx).Raw(`
		UPDATE events c SET canceled_at = @now, remind_at = NULL, updated_at = @now
		FROM events src
		WHERE src.id IN @ids AND c.copied_from_id = src.id AND src.end_at > @now
			AND c.deleted_at IS NULL AND c.canceled_at IS NULL
			AND `+visibleToColumn("src", "c.user_id")+`
		RETURNING c.id, c.user_id, src.id AS source_id`,
		sql.Named("ids", eventIDs), sql.Named("now", now),
	).Scan(&copies).Error
	return copies, err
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
