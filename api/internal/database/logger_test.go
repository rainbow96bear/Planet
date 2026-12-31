package database_test

import (
	"bytes"
	"context"
	"log/slog"
	"planet/internal/database"
	"planet/internal/testdb"
	"planet/internal/trace"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"
)

func TestSlowQueryIsLoggedWithoutValues(t *testing.T) {
	db := testdb.New(t).Session(&gorm.Session{Logger: database.QueryLogger{}})
	var out bytes.Buffer
	before := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&out, nil)))
	defer slog.SetDefault(before)

	req := trace.New("")
	db = db.WithContext(trace.With(context.Background(), req))
	var n int
	db.Raw("SELECT 1 WHERE ? <> ''", "비밀 일정").Scan(&n)
	db.Raw("SELECT nope WHERE ? <> ''", "비밀 일정").Scan(&n)
	if out.Len() > 0 {
		t.Errorf("빠른 조회나 서비스가 남길 오류가 로그에 있다: %s", out.String())
	}
	db.Raw("SELECT 1 FROM pg_sleep(0.25) WHERE ? <> ''", "비밀 일정").Scan(&n)

	log := out.String()
	if strings.Count(log, "\n") != 1 || !strings.Contains(log, "pg_sleep") || strings.Contains(log, "비밀") {
		t.Errorf("로그 = %s", log)
	}
	t.Log(log)
	if queries, total := req.DB(); queries != 3 || total < 200*time.Millisecond {
		t.Errorf("조회 %d번, %v", queries, total)
	}
}
