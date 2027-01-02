package devdata

import (
	"errors"
	"planet/internal/dto"
	"planet/internal/errcode"
	"planet/internal/model"
	"planet/internal/repository"
	"planet/internal/service"
	"planet/internal/testdb"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"
)

func count(t *testing.T, db *gorm.DB, table any) (n int64) {
	t.Helper()
	if err := db.Unscoped().Model(table).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func TestFill(t *testing.T) {
	db := testdb.New(t)
	fill := func(now string) {
		t.Helper()
		at, err := time.ParseInLocation("2006-01-02 15:04", now, kst)
		if err != nil {
			t.Fatal(err)
		}
		if err := Fill(t.Context(), db, at); err != nil {
			t.Fatal(err)
		}
	}
	tables := map[string]any{
		"users": &model.User{}, "events": &model.Event{}, "orbits": &model.Orbit{},
		"feeds": &model.Feed{}, "reactions": &model.Reaction{}, "notifications": &model.Notification{},
	}

	// 말일 늦은 밤에도 그달의 일정이 모두 그달에 들어가야 한다.
	fill("2027-01-31 23:50")
	before := map[string]int64{}
	for name, table := range tables {
		if before[name] = count(t, db, table); before[name] == 0 {
			t.Errorf("%s가 비어 있다", name)
		}
	}
	var outside []string
	db.Model(&model.Event{}).Where("title <> ? AND to_char(start_at AT TIME ZONE 'Asia/Seoul', 'YYYY-MM') <> '2027-01'", reminderTitle).Pluck("title", &outside)
	if len(outside) > 0 {
		t.Errorf("다른 달에 들어간 일정: %v", outside)
	}

	// 테스트하며 바꾼 것은 서버를 다시 켜도 그대로여야 한다.
	dentist := id(haru, "치과", "2027-01", "2027-01-06")
	db.Model(&model.Event{}).Where("id = ?", dentist).Update("title", "바꾼 이름")
	db.Delete(&model.Event{}, "title = ?", "독서 모임")
	db.Delete(&model.Orbit{}, "orbiter_id = ? AND orbited_id = ?", id(haru), id(star))
	before["orbits"]--
	fill("2027-01-31 23:55")
	for name, table := range tables {
		if got := count(t, db, table); got != before[name] {
			t.Errorf("%s: %d → %d", name, before[name], got)
		}
	}
	var event model.Event
	if db.First(&event, "id = ?", dentist); event.Title != "바꾼 이름" {
		t.Errorf("바꾼 일정이 되돌아갔다: %q", event.Title)
	}
	if err := db.First(&model.Event{}, "title = ?", "독서 모임").Error; !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Error("지운 일정이 되살아났다")
	}

	// 달이 바뀌면 그달의 일정이 더해지고 계정은 그대로다.
	fill("2027-02-01 09:00")
	if err := db.First(&model.Event{}, "title = ? AND start_at > ?", "독서 모임", "2027-02-01").Error; err != nil {
		t.Errorf("새 달의 일정이 없다: %v", err)
	}
	if got := count(t, db, &model.User{}); got != before["users"] {
		t.Errorf("계정이 늘었다: %d", got)
	}
}

func TestFillReportsTakenName(t *testing.T) {
	db := testdb.New(t)
	if err := db.Create(&model.User{Username: "someone", Nickname: "하루"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := Fill(t.Context(), db, time.Now()); err == nil || !strings.Contains(err.Error(), haru) {
		t.Errorf("err = %v", err)
	}
	if got := count(t, db, &model.User{}); got != 1 {
		t.Errorf("일부만 들어갔다: %d명", got)
	}
}

// 비밀번호 없이 들어가므로, 테스트 계정이 아니면 절대 열리지 않아야 한다.
func TestLoginOnlyOpensTestAccounts(t *testing.T) {
	db := testdb.New(t)
	if err := Fill(t.Context(), db, time.Now()); err != nil {
		t.Fatal(err)
	}
	for _, u := range []model.User{
		{Username: "local_user", Nickname: "로컬", ProviderID: "local_user"},
		{Username: "kakao_user", Nickname: "카카오", Provider: "kakao", ProviderID: "kakao_user"},
	} {
		if err := db.Create(&u).Error; err != nil {
			t.Fatal(err)
		}
	}
	auth := service.NewAuthService(db, repository.NewUserRepository(db), nil, nil, repository.NewSessionRepository(db))
	for username, want := range map[string]error{
		haru: nil, banned: errcode.AccountDisabled,
		"local_user": errcode.BadCredentials, "kakao_user": errcode.BadCredentials, "nobody": errcode.BadCredentials,
	} {
		if _, err := auth.LoginTestAccount(t.Context(), &dto.TestLoginRequest{Username: username}); !errors.Is(err, want) {
			t.Errorf("%s: err = %v, want %v", username, err, want)
		}
	}
}
