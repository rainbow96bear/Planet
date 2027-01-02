package service

import (
	"errors"
	"planet/internal/errcode"
	"testing"
	"time"

	"planet/internal/dto"
	"planet/internal/model"
	"planet/internal/repository"
)

// 정지하거나 숨긴 동안에는 다른 사람에게 보이지 않고, 되돌리면 모두 그대로 돌아와야 한다.
func TestModeration(t *testing.T) {
	f := newSafetyFixture(t, "owner", "friend", "blockedByOwner")
	db, ids := f.db, f.ids
	users, events, feeds := repository.NewUserRepository(db), repository.NewEventRepository(db), repository.NewFeedRepository(db)
	userSvc := NewUserService(db, users, repository.NewOrbitRepository(db), repository.NewBlockRepository(db), nil, nil, nil, nil)
	eventSvc := NewEventService(db, events, feeds, repository.NewReactionRepository(db), repository.NewNotificationRepository(db), &fakePusher{})
	eventID, otherID := f.publicEvent(t, "owner"), f.publicEvent(t, "owner")
	f.create(t, &model.Orbit{OrbiterID: ids["friend"], OrbitedID: ids["owner"], Status: model.OrbitStatusAccepted})
	f.create(t, &model.Block{BlockerID: ids["owner"], BlockedID: ids["blockedByOwner"]})

	visible := func(when, viewer string, want int) {
		t.Helper()
		check := func(where string, got int, err error) {
			t.Helper()
			if err != nil || got != want {
				t.Errorf("%s: %s의 %s = %d, %v, want %d", when, viewer, where, got, err, want)
			}
		}
		month, err := events.GetEventsByMonth(t.Context(), ids["owner"], 2027, 1, ids[viewer])
		check("프로필 달력", len(month), err)
		seen := 0
		for _, id := range []string{eventID, otherID} {
			if _, err := eventSvc.GetEvent(t.Context(), id, ids[viewer]); err == nil {
				seen++
			} else if !errors.Is(err, errcode.EventNotFound) {
				t.Error(err)
			}
		}
		check("일정 상세", seen, nil)
		if viewer == "owner" {
			return
		}
		explore, err := feeds.FindExploreFeed(t.Context(), ids[viewer], dto.PageQuery{}, 50)
		check("탐색", len(explore), err)
		if viewer == "friend" {
			orbit, err := events.GetOrbitEventsByMonth(t.Context(), ids[viewer], 2027, 1)
			check("Orbit 달력", len(orbit), err)
			feed, err := feeds.FindFeed(t.Context(), ids[viewer], dto.PageQuery{}, 50)
			check("피드", len(feed), err)
		}
	}
	all := func(when string, others int) {
		t.Helper()
		visible(when, "owner", 2)
		visible(when, "friend", others)
		visible(when, "guest", others)
	}
	update := func(table any, id string, values map[string]any) {
		t.Helper()
		if err := db.Model(table).Where("id = ?", id).Updates(values).Error; err != nil {
			t.Fatal(err)
		}
	}
	all("처음", 2)

	// 일정 하나만 숨긴다.
	update(&model.Event{}, eventID, map[string]any{"hidden_at": time.Now(), "hidden_reason": "광고"})
	all("숨긴 뒤", 1)
	detail, err := eventSvc.GetEvent(t.Context(), eventID, ids["owner"])
	if err != nil || !detail.Hidden || detail.HiddenReason != "광고" {
		t.Errorf("작성자에게 보이는 상세 = %+v, %v", detail, err)
	}
	// 고쳐도 숨김이 풀리지 않는다.
	res, err := eventSvc.UpdateEvent(t.Context(), &dto.UpdateEventRequest{ID: eventID, UserID: ids["owner"], Title: "수정", StartAt: detail.StartAt, EndAt: detail.EndAt, Visibility: model.VisibilityPublic})
	if err != nil || !res.Hidden {
		t.Errorf("수정 결과 = %+v, %v", res, err)
	}
	all("숨긴 일정을 고친 뒤", 1)
	update(&model.Event{}, eventID, map[string]any{"hidden_at": nil, "hidden_reason": ""})
	all("숨김을 푼 뒤", 2)

	// 계정을 정지한다.
	profile := func(viewer string, want error) {
		t.Helper()
		if _, err := userSvc.GetProfile(t.Context(), &dto.GetProfileRequest{Username: "owner", RequesterUserId: ids[viewer]}); !errors.Is(err, want) {
			t.Errorf("%s가 본 프로필 err = %v, want %v", viewer, err, want)
		}
		if viewer == "guest" {
			return
		}
		if _, err := f.orbits.Enter(t.Context(), &dto.OrbitRequest{OrbiterID: ids[viewer], OrbitedID: ids["owner"]}); !errors.Is(err, want) {
			t.Errorf("%s의 Orbit err = %v, want %v", viewer, err, want)
		}
	}
	search := func(want int) {
		t.Helper()
		if found, err := users.SearchByKeyword(t.Context(), "owner", ids["friend"]); err != nil || len(found) != want {
			t.Errorf("search = %d, %v, want %d", len(found), err, want)
		}
	}
	search(1)
	update(&model.User{}, ids["owner"], map[string]any{"user_status": model.UserStatusSuspended})
	all("정지한 뒤", 0)
	search(0)
	profile("friend", errcode.UserUnavailable)
	profile("guest", errcode.UserUnavailable)
	profile("blockedByOwner", errcode.UserNotFound) // 차단당한 사실이 드러나면 안 된다

	update(&model.User{}, ids["owner"], map[string]any{"user_status": model.UserStatusActive})
	all("정지를 푼 뒤", 2)
	search(1)
	profile("friend", nil)
}
