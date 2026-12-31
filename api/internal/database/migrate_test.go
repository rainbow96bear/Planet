package database_test

import (
	"sync"
	"testing"

	"planet/internal/database"
	"planet/internal/testdb"
)

func TestMigrateRepeatedly(t *testing.T) {
	db := testdb.New(t) // 여기서 한 번 실행한다
	// 서버를 다시 켜거나 여러 대를 함께 켜도 실패하지 않아야 한다.
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if err := database.Migrate(db); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
}

func TestMigrateFailureChangesNothing(t *testing.T) {
	db := testdb.New(t)
	exec := func(sql string) {
		t.Helper()
		if err := db.Exec(sql).Error; err != nil {
			t.Fatal(err)
		}
	}
	// 마지막 테이블을 바꾸다가 실패하는 상황: 들어 있는 값을 uuid로 바꿀 수 없다.
	exec("DROP TABLE sessions")
	exec("DROP TABLE reports")
	exec("CREATE TABLE reports (id text)")
	exec("INSERT INTO reports VALUES ('not-a-uuid')")

	if err := database.Migrate(db); err == nil {
		t.Fatal("실패를 알리지 않았다")
	}
	if db.Migrator().HasTable("sessions") {
		t.Error("실패했는데 앞의 테이블이 만들어진 채 남았다")
	}
	exec("DROP TABLE reports")
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	if !db.Migrator().HasTable("sessions") || !db.Migrator().HasTable("reports") {
		t.Error("원인을 없앤 뒤에도 테이블이 없다")
	}
}
