package service

import (
	"errors"
	"planet/internal/errcode"
	"slices"
	"testing"

	"planet/internal/dto"
	"planet/internal/model"
	"planet/internal/repository"
	"planet/internal/testdb"
)

func TestOrbitApproval(t *testing.T) {
	db := testdb.New(t)
	users := repository.NewUserRepository(db)
	orbits := repository.NewOrbitRepository(db)
	notifications := repository.NewNotificationRepository(db)
	svc := NewOrbitService(db, users, orbits, repository.NewBlockRepository(db), notifications, &fakePusher{})
	userSvc := NewUserService(db, users, orbits, repository.NewBlockRepository(db), nil, nil, notifications, nil)

	newUser := func(name string) string {
		t.Helper()
		u := &model.User{Username: name, Nickname: name, OrbitApproval: true}
		if err := users.CreateUser(t.Context(), nil, u); err != nil {
			t.Fatal(err)
		}
		return u.ID
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	enter := func(from, to string, want model.OrbitStatus) {
		t.Helper()
		res, err := svc.Enter(t.Context(), &dto.OrbitRequest{OrbiterID: from, OrbitedID: to})
		must(err)
		if res.OrbitStatus != want {
			t.Fatalf("Enter = %q, want %q", res.OrbitStatus, want)
		}
	}
	status := func(from, to string, want model.OrbitStatus) {
		t.Helper()
		got, err := orbits.GetStatus(t.Context(), nil, from, to)
		must(err)
		if got != want {
			t.Fatalf("status = %q, want %q", got, want)
		}
	}
	gravity := func(id string, want int64) {
		t.Helper()
		got, err := orbits.CountGravity(t.Context(), id)
		must(err)
		if got != want {
			t.Fatalf("gravity = %d, want %d", got, want)
		}
	}
	notified := func(id string, want ...model.NotificationType) {
		t.Helper()
		list, err := notifications.FindList(t.Context(), id, dto.PageQuery{}, 30)
		must(err)
		got := []model.NotificationType{}
		for _, n := range list {
			got = append(got, model.NotificationType(n.Type))
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Fatalf("notifications = %v, want %v", got, want)
		}
	}
	setApproval := func(id, name string, on bool) {
		t.Helper()
		_, err := userSvc.UpdateProfile(t.Context(), &dto.UpdateProfileRequest{UserID: id, Nickname: name, OrbitApproval: &on})
		must(err)
	}

	owner, a, b, c := newUser("owner"), newUser("a"), newUser("b"), newUser("c")

	// 새 계정은 승인이 기본이며, 요청만으로는 인원수에 들어가지 않는다.
	enter(a, owner, model.OrbitStatusPending)
	enter(a, owner, model.OrbitStatusPending) // 다시 눌러도 그대로
	gravity(owner, 0)
	notified(owner, model.NotificationTypeOrbitRequested)

	// 요청한 사람이 스스로 수락할 수 없다.
	if err := svc.Accept(t.Context(), &dto.OrbitRequest{OrbiterID: owner, OrbitedID: a}); !errors.Is(err, errcode.OrbitRequestNotFound) {
		t.Fatalf("self accept err = %v", err)
	}
	status(a, owner, model.OrbitStatusPending)

	must(svc.Accept(t.Context(), &dto.OrbitRequest{OrbiterID: a, OrbitedID: owner}))
	status(a, owner, model.OrbitStatusAccepted)
	gravity(owner, 1)
	notified(owner)
	notified(a, model.NotificationTypeOrbitAccepted)

	// 거절하면 요청과 알림이 함께 사라지고, 다른 사람의 관계는 그대로다.
	enter(b, owner, model.OrbitStatusPending)
	must(svc.Remove(t.Context(), &dto.OrbitRequest{OrbiterID: b, OrbitedID: owner}))
	status(b, owner, model.OrbitStatusNone)
	status(a, owner, model.OrbitStatusAccepted)
	notified(owner)

	// 한 사람을 해제해도 다른 사람에게 보낸 알림은 남는다.
	enter(b, owner, model.OrbitStatusPending)
	enter(b, c, model.OrbitStatusPending)
	must(svc.Remove(t.Context(), &dto.OrbitRequest{OrbiterID: b, OrbitedID: c}))
	notified(owner, model.NotificationTypeOrbitRequested)
	notified(c)

	// 승인을 끄면 기다리던 요청이 수락되고, 새 Orbit은 바로 연결된다.
	setApproval(owner, "owner", false)
	status(b, owner, model.OrbitStatusAccepted)
	enter(c, owner, model.OrbitStatusAccepted)
	gravity(owner, 3)

	// 다시 켜도 기존 관계는 유지되고 새 요청부터 승인을 받는다.
	setApproval(owner, "owner", true)
	gravity(owner, 3)
	enter(newUser("d"), owner, model.OrbitStatusPending)

	if _, err := svc.Enter(t.Context(), &dto.OrbitRequest{OrbiterID: a, OrbitedID: a}); !errors.Is(err, errcode.SelfOrbit) {
		t.Fatalf("self orbit err = %v", err)
	}
	if _, err := svc.Enter(t.Context(), &dto.OrbitRequest{OrbiterID: a, OrbitedID: "00000000-0000-0000-0000-000000000000"}); !errors.Is(err, errcode.UserNotFound) {
		t.Fatalf("unknown user err = %v", err)
	}
}
