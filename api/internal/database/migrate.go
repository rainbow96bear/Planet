package database

import (
	"planet/internal/model"

	"gorm.io/gorm"
)

// 다른 용도의 잠금과 겹치지 않게 정한 임의의 값
const migrationLock = 7_304_001

// Migrate는 테이블을 지금 코드에 맞춘다. 모두 성공하거나 아무것도 바뀌지 않는다.
// 일부 테이블만 만들어진 채 서버가 켜지면 몇몇 기능만 조용히 고장 나므로, 실패하면 서버를 켜지 않아야 한다.
func Migrate(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		// 서버 여러 대가 함께 켜져도 한 대씩 처리한다. 트랜잭션이 끝나면 저절로 풀린다.
		if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", migrationLock).Error; err != nil {
			return err
		}
		if err := renameTasksToEvents(tx); err != nil {
			return err
		}
		if err := tx.AutoMigrate(
			&model.User{},
			&model.Event{},
			&model.Orbit{},
			&model.Feed{},
			&model.Notification{},
			&model.Reaction{},
			&model.Session{},
			&model.PushSubscription{},
			&model.Block{},
			&model.Report{},
		); err != nil {
			return err
		}
		// 최신순으로 이어 보는 목록에 쓴다. 여러 모델이 함께 쓰는 BaseModel의 컬럼이라 태그로 만들 수 없다.
		for _, index := range []string{
			"CREATE INDEX IF NOT EXISTS idx_feeds_newest ON feeds (created_at DESC, id DESC)",
			"CREATE INDEX IF NOT EXISTS idx_notifications_newest ON notifications (receiver_id, created_at DESC, id DESC)",
		} {
			if err := tx.Exec(index).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
