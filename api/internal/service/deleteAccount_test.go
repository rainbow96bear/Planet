package service

import (
	"errors"
	"planet/internal/errcode"
	"testing"
	"time"

	"planet/internal/model"
	"planet/internal/repository"
	"planet/internal/testdb"
)

func TestDeleteAccount(t *testing.T) {
	db := testdb.New(t)
	users := repository.NewUserRepository(db)
	svc := NewUserService(db, users, repository.NewOrbitRepository(db), repository.NewBlockRepository(db), nil, nil, nil, nil)
	create := func(v any) {
		t.Helper()
		if err := db.Create(v).Error; err != nil {
			t.Fatal(err)
		}
	}

	ids := map[string]string{}
	events := map[string]string{}
	for _, name := range []string{"leaver", "friend", "other"} {
		u := &model.User{Username: name, Nickname: name}
		create(u)
		ids[name] = u.ID
		e := &model.Event{UserID: u.ID, Title: name, StartAt: time.Now(), EndAt: time.Now()}
		create(e)
		events[name] = e.ID
		create(&model.Feed{ActorID: u.ID, EventID: e.ID, Type: model.EventCreated})
		create(&model.Session{UserID: u.ID, TokenHash: name, ExpiresAt: time.Now().Add(time.Hour)})
		create(&model.PushSubscription{UserID: u.ID, Endpoint: name})
	}
	// 화면에서 지웠지만 DB에는 남아 있는 일정도 함께 없어져야 한다.
	trashed := &model.Event{UserID: ids["leaver"], Title: "trashed", StartAt: time.Now(), EndAt: time.Now()}
	create(trashed)
	if err := db.Delete(trashed).Error; err != nil {
		t.Fatal(err)
	}
	connect := func(from, to string) {
		create(&model.Orbit{OrbiterID: ids[from], OrbitedID: ids[to], Status: model.OrbitStatusAccepted})
		create(&model.Block{BlockerID: ids[from], BlockedID: ids[to]})
		create(&model.Report{ReporterID: ids[from], TargetType: model.ReportTargetEvent, TargetID: events[to], TargetUserID: ids[to], Reason: "spam"})
		create(&model.Reaction{UserID: ids[from], EventID: events[to], Type: model.ReactionTypeLike})
		create(&model.Notification{ReceiverID: ids[to], ActorID: ids[from], TargetID: events[to], TargetType: model.NotificationTargetTypeEvent, Type: model.NotificationTypeReaction})
	}
	connect("leaver", "friend")
	connect("friend", "leaver")
	connect("friend", "other")

	if err := svc.DeleteAccount(t.Context(), ids["leaver"], "friend"); !errors.Is(err, errcode.ConfirmMismatch) {
		t.Fatalf("mismatch err = %v", err)
	}
	if err := svc.DeleteAccount(t.Context(), ids["leaver"], "leaver"); err != nil {
		t.Fatal(err)
	}

	// 남은 사람들의 데이터는 그대로이고 떠난 사람의 흔적은 없어야 한다.
	for _, table := range []struct {
		name string
		want int64
	}{{"users", 2}, {"events", 2}, {"feeds", 2}, {"sessions", 2}, {"push_subscriptions", 2}, {"orbits", 1}, {"blocks", 1}, {"reports", 1}, {"reactions", 1}, {"notifications", 1}} {
		var got int64
		if err := db.Table(table.name).Count(&got).Error; err != nil {
			t.Fatal(err)
		}
		if got != table.want {
			t.Errorf("%s = %d rows, want %d", table.name, got, table.want)
		}
	}

	if _, err := svc.GetMe(t.Context(), ids["leaver"]); !errors.Is(err, errcode.UserNotFound) {
		t.Errorf("GetMe err = %v", err)
	}
	// 같은 아이디로 다시 가입할 수 있다.
	create(&model.User{Username: "leaver", Nickname: "leaver"})
}
