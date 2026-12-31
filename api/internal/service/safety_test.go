package service

import (
	"context"
	"errors"
	"planet/internal/errcode"
	"slices"
	"sync"
	"testing"
	"time"

	"planet/internal/dto"
	"planet/internal/model"
	"planet/internal/repository"
	"planet/internal/testdb"

	"gorm.io/gorm"
)

type safetyFixture struct {
	db     *gorm.DB
	ids    map[string]string
	blocks BlockService
	orbits OrbitService
}

func newSafetyFixture(t *testing.T, names ...string) *safetyFixture {
	t.Helper()
	db := testdb.New(t)
	users, orbits := repository.NewUserRepository(db), repository.NewOrbitRepository(db)
	blocks, notifications := repository.NewBlockRepository(db), repository.NewNotificationRepository(db)
	f := &safetyFixture{
		db:     db,
		ids:    map[string]string{"guest": ""},
		blocks: NewBlockService(db, users, blocks, orbits, notifications),
		orbits: NewOrbitService(db, users, orbits, blocks, notifications, &fakePusher{}),
	}
	for _, name := range names {
		u := &model.User{Username: name, Nickname: name}
		f.create(t, u)
		f.ids[name] = u.ID
	}
	return f
}

func (f *safetyFixture) create(t *testing.T, v any) {
	t.Helper()
	if err := f.db.Create(v).Error; err != nil {
		t.Fatal(err)
	}
}

func (f *safetyFixture) publicEvent(t *testing.T, owner string) string {
	t.Helper()
	start := time.Date(2027, 1, 10, 3, 0, 0, 0, time.UTC)
	e := &model.Event{UserID: f.ids[owner], Title: owner, Description: "내용", StartAt: start, EndAt: start.Add(time.Hour), Visibility: model.VisibilityPublic}
	f.create(t, e)
	f.create(t, &model.Feed{ActorID: f.ids[owner], EventID: e.ID, Type: model.EventCreated})
	return e.ID
}

func TestBlock(t *testing.T) {
	f := newSafetyFixture(t, "a", "b", "c")
	db, ids := f.db, f.ids
	users, events, feeds := repository.NewUserRepository(db), repository.NewEventRepository(db), repository.NewFeedRepository(db)
	notifications := repository.NewNotificationRepository(db)
	userSvc := NewUserService(db, users, repository.NewOrbitRepository(db), repository.NewBlockRepository(db), nil, nil, notifications, nil)
	eventIDs := map[string]string{"a": f.publicEvent(t, "a"), "b": f.publicEvent(t, "b")}
	for _, pair := range [][2]string{{"a", "b"}, {"b", "a"}, {"c", "a"}} {
		f.create(t, &model.Orbit{OrbiterID: ids[pair[0]], OrbitedID: ids[pair[1]], Status: model.OrbitStatusAccepted})
		f.create(t, &model.Notification{ReceiverID: ids[pair[1]], ActorID: ids[pair[0]], TargetID: ids[pair[0]], TargetType: model.NotificationTargetTypeUser, Type: model.NotificationTypeOrbitEntered})
	}

	// sees는 viewer가 owner를 볼 수 있는지 모든 조회 경로에서 확인한다.
	sees := func(viewer, owner string, want bool) {
		t.Helper()
		report := func(where string, got bool, err error) {
			t.Helper()
			if err != nil {
				t.Fatal(where, err)
			}
			if got != want {
				t.Errorf("%s: %s가 %s를 볼 수 있음 = %v, want %v", where, viewer, owner, got, want)
			}
		}
		month, err := events.GetEventsByMonth(t.Context(), ids[owner], 2027, 1, ids[viewer])
		report("calendar", len(month) == 1, err)
		_, err = events.GetVisibleEvent(t.Context(), eventIDs[owner], ids[viewer])
		report("event", err == nil, nil)
		explore, err := feeds.FindExploreFeed(t.Context(), ids[viewer], dto.PageQuery{}, 50)
		report("explore", slices.ContainsFunc(explore, func(r *dto.GetFeedResponse) bool { return r.ActorID == ids[owner] }), err)
		found, err := users.SearchByKeyword(t.Context(), owner, ids[viewer])
		report("search", len(found) == 1, err)
	}
	all := func(want bool) {
		t.Helper()
		sees("a", "b", want)
		sees("b", "a", want)
		sees("c", "a", true)
		sees("guest", "a", true) // 로그인하지 않으면 누구인지 알 수 없어 전체 공개 일정은 보인다
		sees("a", "a", true)
	}

	all(true)
	if err := f.blocks.Block(t.Context(), ids["a"], ids["a"]); !errors.Is(err, errcode.SelfBlock) {
		t.Errorf("self block err = %v", err)
	}
	for _, id := range []string{"not-a-uuid", "00000000-0000-4000-8000-000000000000"} {
		if err := f.blocks.Block(t.Context(), ids["a"], id); !errors.Is(err, errcode.UserNotFound) {
			t.Errorf("Block(%q) err = %v", id, err)
		}
	}
	for range 2 { // 두 번 눌러도 결과가 같다
		if err := f.blocks.Block(t.Context(), ids["a"], ids["b"]); err != nil {
			t.Fatal(err)
		}
	}
	all(false)

	var orbits, notis int64
	db.Model(&model.Orbit{}).Count(&orbits)
	db.Model(&model.Notification{}).Count(&notis)
	if orbits != 1 || notis != 1 {
		t.Errorf("orbits, notifications = %d, %d, want 1, 1 (c → a만 남아야 한다)", orbits, notis)
	}

	profile, err := userSvc.GetProfile(t.Context(), &dto.GetProfileRequest{Username: "b", RequesterUserId: ids["a"]})
	if err != nil || !profile.IsBlocked {
		t.Errorf("차단한 사람의 프로필 = %+v, %v", profile, err)
	}
	if _, err := userSvc.GetProfile(t.Context(), &dto.GetProfileRequest{Username: "a", RequesterUserId: ids["b"]}); !errors.Is(err, errcode.UserNotFound) {
		t.Errorf("나를 차단한 사람의 프로필 err = %v", err)
	}
	if _, err := f.orbits.Enter(t.Context(), &dto.OrbitRequest{OrbiterID: ids["a"], OrbitedID: ids["b"]}); !errors.Is(err, errcode.UserBlocked) {
		t.Errorf("차단한 사람을 Orbit err = %v", err)
	}
	if _, err := f.orbits.Enter(t.Context(), &dto.OrbitRequest{OrbiterID: ids["b"], OrbitedID: ids["a"]}); !errors.Is(err, errcode.UserNotFound) {
		t.Errorf("나를 차단한 사람을 Orbit err = %v", err)
	}

	blocked, err := f.blocks.GetBlocked(t.Context(), ids["a"])
	if err != nil || len(blocked) != 1 || blocked[0].Username != "b" {
		t.Errorf("blocked = %+v, %v", blocked, err)
	}
	if list, err := f.blocks.GetBlocked(t.Context(), ids["b"]); err != nil || len(list) != 0 {
		t.Errorf("차단당한 사람에게 보이는 목록 = %+v, %v", list, err)
	}

	// 상대는 내 차단을 풀 수 없다.
	if err := f.blocks.Unblock(t.Context(), ids["b"], ids["a"]); err != nil {
		t.Fatal(err)
	}
	all(false)
	if err := f.blocks.Unblock(t.Context(), ids["a"], ids["b"]); err != nil {
		t.Fatal(err)
	}
	all(true)
}

// 차단과 Orbit이 동시에 일어나도 차단한 뒤에 Orbit이 남지 않아야 한다.
func TestBlockRace(t *testing.T) {
	f := newSafetyFixture(t, "a", "b")
	for range 20 {
		var wg sync.WaitGroup
		wg.Go(func() {
			if err := f.blocks.Block(t.Context(), f.ids["a"], f.ids["b"]); err != nil {
				t.Error(err)
			}
		})
		wg.Go(func() {
			_, err := f.orbits.Enter(t.Context(), &dto.OrbitRequest{OrbiterID: f.ids["b"], OrbitedID: f.ids["a"]})
			if err != nil && !errors.Is(err, errcode.UserNotFound) {
				t.Error(err)
			}
		})
		wg.Wait()
		var orbits int64
		f.db.Model(&model.Orbit{}).Count(&orbits)
		if orbits != 0 {
			t.Fatal("차단했는데 Orbit이 남았다")
		}
		if err := f.blocks.Unblock(t.Context(), f.ids["a"], f.ids["b"]); err != nil {
			t.Fatal(err)
		}
	}
}

func TestOrbitLists(t *testing.T) {
	f := newSafetyFixture(t, "me", "friend", "waiting", "fan")
	orbit := func(from, to string, status model.OrbitStatus) {
		f.create(t, &model.Orbit{OrbiterID: f.ids[from], OrbitedID: f.ids[to], Status: status})
	}
	orbit("me", "friend", model.OrbitStatusAccepted)
	orbit("me", "waiting", model.OrbitStatusPending)
	orbit("fan", "me", model.OrbitStatusAccepted)

	check := func(name string, find func(context.Context, *dto.GetOrbitUsersRequest) ([]*dto.OrbitUserResponse, error), status model.OrbitStatus, want ...string) {
		t.Helper()
		list, err := find(t.Context(), &dto.GetOrbitUsersRequest{UserID: f.ids["me"], Status: status})
		if err != nil {
			t.Fatal(err)
		}
		got := []string{}
		for _, u := range list {
			got = append(got, u.Username)
		}
		if !slices.Equal(got, append([]string{}, want...)) {
			t.Errorf("%s %s = %v, want %v", name, status, got, want)
		}
	}
	check("orbiting", f.orbits.GetOrbiting, model.OrbitStatusAccepted, "friend")
	check("orbiting", f.orbits.GetOrbiting, model.OrbitStatusPending, "waiting")
	check("orbiters", f.orbits.GetOrbiters, model.OrbitStatusAccepted, "fan")
	check("orbiters", f.orbits.GetOrbiters, model.OrbitStatusPending)
}

func TestReport(t *testing.T) {
	f := newSafetyFixture(t, "reporter", "target", "blocker")
	db, ids := f.db, f.ids
	svc := NewReportService(repository.NewReportRepository(db), repository.NewUserRepository(db), repository.NewEventRepository(db))
	eventID := f.publicEvent(t, "target")
	hidden := &model.Event{UserID: ids["target"], Title: "비밀", StartAt: time.Now(), EndAt: time.Now(), Visibility: model.VisibilityPrivate}
	f.create(t, hidden)

	send := func(kind model.ReportTargetType, id string, want error) {
		t.Helper()
		err := svc.Create(t.Context(), &dto.CreateReportRequest{ReporterID: ids["reporter"], TargetType: kind, TargetID: id, Reason: "spam", Detail: " 광고 "})
		if !errors.Is(err, want) {
			t.Fatalf("report %s err = %v, want %v", kind, err, want)
		}
	}
	count := func(want int64) {
		t.Helper()
		var got int64
		db.Model(&model.Report{}).Count(&got)
		if got != want {
			t.Fatalf("reports = %d, want %d", got, want)
		}
	}

	send(model.ReportTargetEvent, eventID, nil)
	send(model.ReportTargetEvent, eventID, nil) // 같은 신고는 하나만 남는다
	send(model.ReportTargetUser, ids["target"], nil)
	send(model.ReportTargetEvent, hidden.ID, errcode.EventNotFound)
	send(model.ReportTargetUser, ids["reporter"], errcode.SelfReport)
	if err := f.blocks.Block(t.Context(), ids["blocker"], ids["reporter"]); err != nil {
		t.Fatal(err)
	}
	send(model.ReportTargetUser, ids["blocker"], nil) // 나를 차단한 사람도 신고할 수 있다
	count(3)

	// 신고한 뒤 고치거나 지워도 당시 내용이 남는다.
	if err := db.Model(&model.Event{}).Where("id = ?", eventID).Update("title", "바뀐 제목").Error; err != nil {
		t.Fatal(err)
	}
	var saved model.Report
	if err := db.Where("target_id = ?", eventID).First(&saved).Error; err != nil {
		t.Fatal(err)
	}
	if saved.Snapshot != "target\n내용" || saved.TargetUserID != ids["target"] || saved.Detail != "광고" {
		t.Errorf("saved = %+v", saved)
	}

	// 처리한 뒤에는 다시 신고할 수 있다.
	if err := db.Model(&saved).Update("resolved_at", time.Now()).Error; err != nil {
		t.Fatal(err)
	}
	send(model.ReportTargetEvent, eventID, nil)
	count(4)

	for range dailyReportLimit - 4 {
		f.create(t, &model.Report{ReporterID: ids["reporter"], TargetType: model.ReportTargetUser, TargetID: f.publicEvent(t, "target"), TargetUserID: ids["target"], Reason: "spam"})
	}
	send(model.ReportTargetUser, ids["target"], errcode.TooManyReports)
}
