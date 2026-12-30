package repository

import (
	"planet/internal/dto"
	"planet/internal/model"
	"time"

	"gorm.io/gorm"
)

type TaskRepository interface {
	CreateTask(tx *gorm.DB, task *model.Task) error
	DeleteTask(tx *gorm.DB, taskId string) error
	UpdateTask(tx *gorm.DB, task *model.Task) error
	GetTaskByID(taskId string) (*model.Task, error)
	GetVisibleTask(taskID, viewerID string) (*model.Task, error)
	GetTasksByMonth(userid string, year, month int, viewerID string) ([]*model.Task, error)
	GetOrbitSchedulesByMonth(orbiterID string, year, month int) ([]*dto.OrbitScheduleResponse, error)
	ToggleTask(tx *gorm.DB, taskId string) (*model.Task, error)
}

type taskRepository struct {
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

func NewTaskRepository(db *gorm.DB) TaskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) getDB(tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db
}

func (r *taskRepository) CreateTask(tx *gorm.DB, task *model.Task) error {
	return r.getDB(tx).Create(task).Error
}

// UpdateTask는 Title/Description/StartAt/EndAt/Visibility만 갱신한다.
// UserID/IsCompleted/DeletedAt 등은 이 경로로 바뀌지 않도록 Select로 컬럼을 한정한다.
func (r *taskRepository) UpdateTask(tx *gorm.DB, task *model.Task) error {
	return r.getDB(tx).Model(&model.Task{}).
		Where("id = ?", task.ID).
		Select("Title", "Description", "StartAt", "EndAt", "Visibility").
		Updates(task).Error
}

func (r *taskRepository) DeleteTask(tx *gorm.DB, taskId string) error {
	return r.getDB(tx).Where("id = ?", taskId).Delete(&model.Task{}).Error
}

func (r *taskRepository) GetTaskByID(taskId string) (*model.Task, error) {
	var task model.Task
	if err := r.db.Where("id = ?", taskId).First(&task).Error; err != nil {
		return nil, err
	}
	return &task, nil
}

// GetVisibleTask는 viewerID가 볼 수 있는 일정만 반환한다.
// 볼 수 없는 일정은 존재 여부를 알리지 않도록 없는 일정과 같은 오류(ErrRecordNotFound)를 준다.
func (r *taskRepository) GetVisibleTask(taskID, viewerID string) (*model.Task, error) {
	var task model.Task
	visible, viewer := visibleTo("tasks", viewerID)
	if err := r.db.Where("id = ?", taskID).Where(visible, viewer).First(&task).Error; err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *taskRepository) GetTasksByMonth(userid string, year, month int, viewerID string) ([]*model.Task, error) {
	var tasks []*model.Task

	startDate, endDate := monthRange(year, month)

	visible, viewer := visibleTo("tasks", viewerID)
	if err := r.db.
		Where("user_id = ? AND start_at >= ? AND start_at < ?", userid, startDate, endDate).
		Where(visible, viewer).
		Find(&tasks).Error; err != nil {
		return nil, err
	}

	return tasks, nil
}

// GetOrbitSchedulesByMonth는 orbiterID(요청자)가 Orbit한 사용자들의
// Task 중 볼 수 있는 것만 Calendar 조회 범위(year/month) 내에서 가져온다.
//
// Private Task는 SQL WHERE 절에서 원천적으로 제외된다 — Backend가 Private
// 데이터를 응답에 담아 Frontend로 내려보내는 일 자체가 없다.
//
// feedRepository.FindFeed와 동일하게, orbits 테이블을 서브쿼리로 IN 절에 넣어
// "내가 Orbit한 사람 목록"과 "그 사람들의 Task 조회"를 한 쿼리로 처리한다.
func (r *taskRepository) GetOrbitSchedulesByMonth(orbiterID string, year, month int) ([]*dto.OrbitScheduleResponse, error) {
	var result []*dto.OrbitScheduleResponse

	startDate, endDate := monthRange(year, month)

	visible, viewer := visibleTo("t", orbiterID)
	err := r.db.
		Table("tasks t").
		Select(`
			t.id,
			t.user_id,
			u.nickname      AS nickname,
			u.profile_image AS profile_image,
			t.title,
			t.start_at,
			t.end_at
		`).
		Joins("JOIN users u ON u.id = t.user_id AND u.deleted_at IS NULL").
		Where("t.user_id IN (?)",
			r.db.Table("orbits").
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

func (r *taskRepository) ToggleTask(tx *gorm.DB, taskId string) (*model.Task, error) {
	var task model.Task
	if err := r.getDB(tx).Where("id = ?", taskId).First(&task).Error; err != nil {
		return nil, err
	}
	task.IsCompleted = !task.IsCompleted
	if err := r.getDB(tx).Model(&task).Update("is_completed", task.IsCompleted).Error; err != nil {
		return nil, err
	}
	return &task, nil
}
