package service

import (
	"errors"
	"fmt"
	"planet/internal/dto"
	"planet/internal/errcode"
	"planet/internal/model"
	"planet/internal/repository"
	"planet/internal/testdb"
	"strings"
	"testing"
	"time"
)

func kstTime(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.ParseInLocation("2006-01-02 15:04", s, kst)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestOccurrences(t *testing.T) {
	const mon, wed = time.Monday, time.Wednesday
	for _, c := range []struct {
		name, start string
		repeat      dto.EventRepeat
		want        string
	}{
		{"매일, 마지막 날 포함", "2026-12-30 23:30", dto.EventRepeat{Freq: "daily", Until: "2027-01-02"}, "12-30 12-31 01-01 01-02"},
		{"매주, 요일을 비우면 시작하는 날", "2026-12-30 09:00", dto.EventRepeat{Freq: "weekly", Until: "2027-01-13"}, "12-30 01-06 01-13"},
		{"매주 월수", "2026-12-30 09:00", dto.EventRepeat{Freq: "weekly", Weekdays: []time.Weekday{mon, wed}, Until: "2027-01-06"}, "12-30 01-04 01-06"},
		{"시작하는 날이 고른 요일이 아님", "2026-12-30 09:00", dto.EventRepeat{Freq: "weekly", Weekdays: []time.Weekday{mon}, Until: "2027-01-11"}, "01-04 01-11"},
		// UTC로는 전날이라 시간대를 잘못 쓰면 요일이 하루 밀린다.
		{"새벽 일정", "2026-12-30 00:00", dto.EventRepeat{Freq: "weekly", Weekdays: []time.Weekday{wed}, Until: "2027-01-06"}, "12-30 01-06"},
		{"매월 31일은 말일로", "2026-12-31 09:00", dto.EventRepeat{Freq: "monthly", Until: "2027-04-30"}, "12-31 01-31 02-28 03-31 04-30"},
		{"하루뿐이어도 된다", "2026-12-30 09:00", dto.EventRepeat{Freq: "daily", Until: "2026-12-30"}, "12-30"},
	} {
		start := kstTime(t, c.start)
		got, err := occurrences(start.UTC(), &c.repeat)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		days := make([]string, len(got))
		for i, d := range got {
			days[i] = d.Format("01-02")
			if d.Format("15:04") != start.Format("15:04") {
				t.Errorf("%s: time moved to %s", c.name, d)
			}
		}
		if strings.Join(days, " ") != c.want {
			t.Errorf("%s: %v, want %s", c.name, days, c.want)
		}
	}

	start := kstTime(t, "2026-12-30 09:00")
	if got, err := occurrences(start, &dto.EventRepeat{Freq: "daily", Until: "2027-12-30"}); err != nil || len(got) != 366 {
		t.Errorf("one year = %d, %v", len(got), err)
	}
	for until, want := range map[string]error{"2027-12-31": errcode.RepeatTooLong, "2026-12-29": errcode.RepeatEmpty} {
		if _, err := occurrences(start, &dto.EventRepeat{Freq: "daily", Until: until}); !errors.Is(err, want) {
			t.Errorf("until %s: err = %v", until, err)
		}
	}
}

func TestRepeatingEvents(t *testing.T) {
	db := testdb.New(t)
	events, notifications := repository.NewEventRepository(db), repository.NewNotificationRepository(db)
	svc := NewEventService(db, events, repository.NewFeedRepository(db), repository.NewReactionRepository(db), notifications, &fakePusher{})
	me, other := newTestUser(t, db, "me"), newTestUser(t, db, "other")

	// 알림 시각이 지나지 않도록 항상 앞으로의 날짜를 쓴다.
	tomorrow := time.Now().In(kst).AddDate(0, 0, 1)
	start := time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 9, 0, 0, 0, kst)
	ten, sixty := 10, 60
	create := func(owner *model.User, title string) *dto.CreateEventResponse {
		t.Helper()
		e, err := svc.CreateEvent(t.Context(), &dto.CreateEventRequest{
			UserID: owner.ID, Title: title, StartAt: start, EndAt: start.Add(time.Hour), RemindBefore: &ten,
			Repeat: &dto.EventRepeat{Freq: "daily", Until: start.AddDate(0, 0, 4).Format(time.DateOnly)},
		})
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	// list는 반복 일정을 "며칠째 시각 제목 알림(분)"으로 보여준다.
	list := func(seriesID *string) []*model.Event {
		t.Helper()
		var all []*model.Event
		if err := db.Where("series_id = ?", *seriesID).Order("start_at").Find(&all).Error; err != nil {
			t.Fatal(err)
		}
		return all
	}
	expect := func(step string, seriesID *string, want ...string) {
		t.Helper()
		got := []string{}
		for _, e := range list(seriesID) {
			local := e.StartAt.In(kst)
			remind := -1
			if e.RemindAt != nil {
				remind = int(e.StartAt.Sub(*e.RemindAt).Minutes())
			}
			got = append(got, fmt.Sprintf("%d %s-%s %s %d", int(local.Sub(start.Add(-9*time.Hour)).Hours())/24, local.Format("15:04"), e.EndAt.In(kst).Format("15:04"), e.Title, remind))
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s:\n got %q\nwant %q", step, got, want)
		}
	}
	update := func(e *model.Event, scope dto.EventScope, change func(*dto.UpdateEventRequest)) {
		t.Helper()
		req := &dto.UpdateEventRequest{ID: e.ID, UserID: me.ID, Title: e.Title, StartAt: e.StartAt, EndAt: e.EndAt, Visibility: e.Visibility, RemindBefore: e.RemindBefore, Scope: scope}
		change(req)
		res, err := svc.UpdateEvent(t.Context(), req)
		if err != nil {
			t.Fatal(err)
		}
		if res.ID != e.ID || res.Title != req.Title || !res.StartAt.Equal(req.StartAt) {
			t.Errorf("response = %+v", res)
		}
	}

	series, untouched := create(me, "run").SeriesID, create(other, "theirs").SeriesID
	expect("create", series, "0 09:00-10:00 run 10", "1 09:00-10:00 run 10", "2 09:00-10:00 run 10", "3 09:00-10:00 run 10", "4 09:00-10:00 run 10")
	var feeds int64
	if db.Model(&model.Feed{}).Where("actor_id = ?", me.ID).Count(&feeds); feeds != 1 {
		t.Errorf("feeds = %d", feeds)
	}

	update(list(series)[3], dto.EventScopeThis, func(r *dto.UpdateEventRequest) { r.Title = "race" })
	// 시간과 알림만 바꾸면 따로 고쳐 둔 제목은 남는다.
	update(list(series)[1], dto.EventScopeFollowing, func(r *dto.UpdateEventRequest) {
		r.StartAt, r.EndAt, r.RemindBefore = r.StartAt.Add(-2*time.Hour), r.EndAt.Add(-90*time.Minute), &sixty
	})
	expect("update following", series, "0 09:00-10:00 run 10", "1 07:00-08:30 run 60", "2 07:00-08:30 run 60", "3 07:00-08:30 race 60", "4 07:00-08:30 run 60")

	// 날짜를 옮기면 이후 일정도 같은 만큼 옮긴다.
	update(list(series)[2], dto.EventScopeFollowing, func(r *dto.UpdateEventRequest) {
		r.StartAt, r.EndAt, r.RemindBefore = r.StartAt.AddDate(0, 0, 7), r.EndAt.AddDate(0, 0, 7), nil
	})
	expect("move following", series, "0 09:00-10:00 run 10", "1 07:00-08:30 run 60", "9 07:00-08:30 run -1", "10 07:00-08:30 race -1", "11 07:00-08:30 run -1")

	all := list(series)
	for _, e := range []*model.Event{all[1], all[4]} {
		if err := db.Create(&model.Reaction{EventID: e.ID, UserID: other.ID, Type: model.ReactionTypeLike}).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Create(&model.Notification{ReceiverID: me.ID, ActorID: other.ID, TargetID: e.ID, TargetType: model.NotificationTargetTypeEvent, Type: model.NotificationTypeReaction}).Error; err != nil {
			t.Fatal(err)
		}
	}
	remove := func(userID string, e *model.Event, scope dto.EventScope) error {
		return svc.DeleteEvent(t.Context(), &dto.DeleteEventRequest{ID: e.ID, UserID: userID, Scope: scope})
	}
	if remove(other.ID, all[0], dto.EventScopeFollowing) == nil {
		t.Error("deleted another user's series")
	}
	if err := remove(me.ID, all[0], dto.EventScopeThis); err != nil {
		t.Fatal(err)
	}
	if err := remove(me.ID, all[2], dto.EventScopeFollowing); err != nil {
		t.Fatal(err)
	}
	expect("delete", series, "1 07:00-08:30 run 60")
	for _, table := range []string{"reactions", "notifications"} {
		var n int64
		if db.Table(table).Count(&n); n != 1 {
			t.Errorf("%s = %d", table, n)
		}
	}
	if n := len(list(untouched)); n != 5 {
		t.Errorf("other user's series = %d", n)
	}

	// 반복하지 않는 일정에 범위를 보내도 그 일정만 바뀐다.
	single, err := svc.CreateEvent(t.Context(), &dto.CreateEventRequest{UserID: me.ID, Title: "single", StartAt: start, EndAt: start.Add(time.Hour)})
	if err != nil || single.SeriesID != nil {
		t.Fatalf("%+v, %v", single, err)
	}
	if err := svc.DeleteEvent(t.Context(), &dto.DeleteEventRequest{ID: single.ID, UserID: me.ID, Scope: dto.EventScopeFollowing}); err != nil {
		t.Fatal(err)
	}
	expect("after single delete", series, "1 07:00-08:30 run 60")
}
