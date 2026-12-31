// Package testdb는 실제 PostgreSQL이 필요한 테스트를 돕는다.
package testdb

import (
	"fmt"
	"os"
	"planet/internal/model"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// New는 테스트마다 빈 스키마를 만든다. TEST_DATABASE_DSN이 없으면 건너뛴다.
func New(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN이 없어 DB 테스트를 건너뜁니다")
	}
	open := func(dsn string) *gorm.DB {
		db, err := gorm.Open(postgres.New(postgres.Config{DSN: dsn, PreferSimpleProtocol: true}), &gorm.Config{TranslateError: true})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if conn, err := db.DB(); err == nil {
				_ = conn.Close()
			}
		})
		return db
	}

	schema := fmt.Sprintf("test_%d", time.Now().UnixNano())
	admin := open(dsn)
	if err := admin.Exec("CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Exec("DROP SCHEMA " + schema + " CASCADE") })

	db := open(dsn + " search_path=" + schema)
	if err := db.AutoMigrate(&model.User{}, &model.Event{}, &model.Orbit{}, &model.Feed{}, &model.Notification{}, &model.Reaction{}, &model.Session{}, &model.PushSubscription{}, &model.Block{}, &model.Report{}); err != nil {
		t.Fatal(err)
	}
	return db
}
