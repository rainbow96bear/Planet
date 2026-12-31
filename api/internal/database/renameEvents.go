package database

import (
	"log/slog"

	"gorm.io/gorm"
)

// renameTasksToEvents는 이전 이름(tasks, task_id)으로 만든 DB를 새 이름으로 바꾼다.
// AutoMigrate는 이름 변경을 알지 못해 빈 테이블을 새로 만들므로 그보다 먼저 호출해야 한다.
// 이미 바뀌었거나 새 DB라면 아무 일도 하지 않는다.
func renameTasksToEvents(db *gorm.DB) error {
	m := db.Migrator()
	if !m.HasTable("tasks") || m.HasTable("events") {
		return nil
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		for _, sql := range []string{
			"ALTER TABLE tasks RENAME TO events",
			"ALTER TABLE feeds RENAME COLUMN task_id TO event_id",
			"ALTER TABLE reactions RENAME COLUMN task_id TO event_id",
			"UPDATE feeds SET type = replace(type, 'task.', 'event.')",
			"UPDATE notifications SET target_type = 'event' WHERE target_type = 'task'",
		} {
			if err := tx.Exec(sql).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil {
		slog.Info("renamed tasks to events")
	}
	return err
}
