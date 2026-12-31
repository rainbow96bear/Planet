package repository

import (
	"errors"
	"slices"
	"testing"
	"time"

	"planet/internal/dto"
	"planet/internal/model"
	"planet/internal/testdb"

	"gorm.io/gorm"
)

func TestVisibility(t *testing.T) {
	db := testdb.New(t)
	create := func(v any) {
		t.Helper()
		if err := db.Create(v).Error; err != nil {
			t.Fatal(err)
		}
	}

	ids := map[string]string{"guest": ""}
	for _, name := range []string{"owner", "orbiter", "requester", "followed", "stranger"} {
		u := &model.User{Username: name, Nickname: name}
		create(u)
		ids[name] = u.ID
	}
	orbit := func(from, to string, status model.OrbitStatus) {
		create(&model.Orbit{OrbiterID: ids[from], OrbitedID: ids[to], Status: status})
	}
	orbit("orbiter", "owner", model.OrbitStatusAccepted)
	orbit("requester", "owner", model.OrbitStatusPending) // 아직 수락되지 않음
	orbit("owner", "followed", model.OrbitStatusAccepted) // 방향이 반대라 권한이 없음

	eventIDs := map[string]string{}
	start := time.Date(2027, 1, 10, 9, 0, 0, 0, kst)
	for _, v := range []model.Visibility{model.VisibilityPrivate, model.VisibilityOrbiters, model.VisibilityPublic} {
		event := &model.Event{UserID: ids["owner"], Title: string(v), StartAt: start, EndAt: start.Add(time.Hour), Visibility: v}
		create(event)
		create(&model.Feed{ActorID: ids["owner"], EventID: event.ID, Type: model.EventCreated})
		eventIDs[string(v)] = event.ID
	}

	events, feeds := NewEventRepository(db), NewFeedRepository(db)
	all, shared, public := []string{"orbiters", "private", "public"}, []string{"orbiters", "public"}, []string{"public"}

	check := func(t *testing.T, where string, got []string, err error, want []string) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", where, err)
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("%s = %v, want %v", where, got, want)
		}
	}
	feedTitles := func(list []*dto.GetFeedResponse) (titles []string) {
		for _, f := range list {
			titles = append(titles, *f.EventTitle)
		}
		return titles
	}

	tests := []struct {
		viewer  string
		profile []string // 프로필에서 보이는 일정
		orbit   []string // Orbit 캘린더와 피드에 보이는 일정
	}{
		{"owner", all, nil},
		{"orbiter", shared, shared},
		{"requester", public, nil},
		{"followed", public, nil},
		{"stranger", public, nil},
		{"guest", public, nil},
	}
	for _, tt := range tests {
		t.Run(tt.viewer, func(t *testing.T) {
			viewer := ids[tt.viewer]

			month, err := events.GetEventsByMonth(t.Context(), ids["owner"], 2027, 1, viewer)
			var titles []string
			for _, event := range month {
				titles = append(titles, event.Title)
			}
			check(t, "profile", titles, err, tt.profile)

			for title, id := range eventIDs {
				_, err := events.GetVisibleEvent(t.Context(), id, viewer)
				if visible := slices.Contains(tt.profile, title); visible != (err == nil) {
					t.Errorf("GetVisibleEvent(%s) err = %v, want visible = %v", title, err, visible)
				} else if !visible && !errors.Is(err, gorm.ErrRecordNotFound) {
					t.Errorf("GetVisibleEvent(%s) err = %v, want ErrRecordNotFound", title, err)
				}
			}

			explore, err := feeds.FindExploreFeed(t.Context(), viewer, dto.PageQuery{}, 20)
			check(t, "explore", feedTitles(explore), err, public)

			if viewer == "" {
				return // 아래 두 조회는 로그인해야 호출할 수 있다
			}
			events, err := events.GetOrbitEventsByMonth(t.Context(), viewer, 2027, 1)
			titles = nil
			for _, s := range events {
				titles = append(titles, s.Title)
			}
			check(t, "orbit calendar", titles, err, tt.orbit)

			feed, err := feeds.FindFeed(t.Context(), viewer, dto.PageQuery{}, 20)
			check(t, "feed", feedTitles(feed), err, tt.orbit)
		})
	}

	t.Run("내보내면 바로 숨겨진다", func(t *testing.T) {
		if err := NewOrbitRepository(db).Delete(t.Context(), nil, ids["orbiter"], ids["owner"]); err != nil {
			t.Fatal(err)
		}
		month, err := events.GetEventsByMonth(t.Context(), ids["owner"], 2027, 1, ids["orbiter"])
		var titles []string
		for _, event := range month {
			titles = append(titles, event.Title)
		}
		check(t, "profile", titles, err, public)
	})

	t.Run("공개 범위를 지정하지 않으면 나만 보기", func(t *testing.T) {
		event := &model.Event{UserID: ids["owner"], Title: "default", StartAt: start, EndAt: start}
		create(event)
		saved, err := events.GetEventByID(t.Context(), event.ID)
		if err != nil || saved.Visibility != model.VisibilityPrivate {
			t.Fatalf("visibility = %q, err = %v", saved.Visibility, err)
		}
	})
}
