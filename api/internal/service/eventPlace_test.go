package service

import (
	"planet/internal/dto"
	"planet/internal/model"
	"planet/internal/repository"
	"planet/internal/testdb"
	"testing"
	"time"

	"github.com/gin-gonic/gin/binding"
)

func TestPlaceAndLink(t *testing.T) {
	db := testdb.New(t)
	users := repository.NewUserRepository(db)
	events := repository.NewEventRepository(db)
	svc := NewEventService(db, events, repository.NewFeedRepository(db), repository.NewReactionRepository(db), repository.NewNotificationRepository(db), &fakePusher{})

	owner := &model.User{Username: "owner", Nickname: "주인"}
	friend := &model.User{Username: "friend", Nickname: "친구"}
	for _, u := range []*model.User{owner, friend} {
		if err := users.CreateUser(t.Context(), nil, u); err != nil {
			t.Fatal(err)
		}
	}

	start := time.Date(2027, 1, 20, 9, 0, 0, 0, time.UTC)
	created, err := svc.CreateEvent(t.Context(), &dto.CreateEventRequest{
		UserID: owner.ID, Title: "공연", Place: "잠실", Link: "https://example.com/a", StartAt: start, EndAt: start.Add(time.Hour),
		Visibility: model.VisibilityPublic, Repeat: &dto.EventRepeat{Freq: "daily", Until: "2027-01-22"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Place != "잠실" || created.Link != "https://example.com/a" {
		t.Errorf("등록 응답 = %q %q", created.Place, created.Link)
	}

	// 이후 모두를 고치면 장소는 함께 바뀌고, 지운 링크는 모두 지워진다.
	if _, err := svc.UpdateEvent(t.Context(), &dto.UpdateEventRequest{
		ID: created.ID, UserID: owner.ID, Title: "공연", Place: "고척", StartAt: start, EndAt: start.Add(time.Hour),
		Visibility: model.VisibilityPublic, Scope: dto.EventScopeFollowing,
	}); err != nil {
		t.Fatal(err)
	}
	list, err := svc.GetEventsByMonth(t.Context(), &dto.GetEventsByMonthRequest{UserID: owner.ID, RequesterUserId: friend.ID, Year: 2027, Month: 1})
	if err != nil || len(list) != 3 {
		t.Fatalf("일정 %d개, err = %v", len(list), err)
	}
	for _, e := range list {
		if e.Place != "고척" || e.Link != "" {
			t.Errorf("%v: %q %q", e.StartAt, e.Place, e.Link)
		}
	}

	// 내 일정에 추가하면 장소도 따라온다.
	if err := svc.CopyEvent(t.Context(), &dto.CopyEventRequest{ID: created.ID, UserID: friend.ID}); err != nil {
		t.Fatal(err)
	}
	var copied model.Event
	if err := db.First(&copied, "user_id = ?", friend.ID).Error; err != nil || copied.Place != "고척" {
		t.Errorf("추가한 일정의 장소 = %q, err = %v", copied.Place, err)
	}
}

func TestLinkAcceptsOnlyWebAddresses(t *testing.T) {
	start := time.Now()
	for link, ok := range map[string]bool{
		"":                        true,
		"https://example.com/a?b": true,
		"http://example.com":      true,
		"javascript:alert(1)":     false,
		"data:text/html,x":        false,
		"//example.com":           false,
		"example.com":             false,
		"ftp://example.com":       false,
	} {
		req := dto.CreateEventRequest{Title: "일정", Link: link, StartAt: start, EndAt: start.Add(time.Hour)}
		if err := binding.Validator.ValidateStruct(&req); (err == nil) != ok {
			t.Errorf("%q: err = %v", link, err)
		}
	}
}
