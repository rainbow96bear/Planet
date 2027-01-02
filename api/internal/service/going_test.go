package service

import (
	"errors"
	"fmt"
	"planet/internal/dto"
	"planet/internal/errcode"
	"planet/internal/model"
	"planet/internal/repository"
	"planet/internal/testdb"
	"slices"
	"testing"
	"time"

	"gorm.io/gorm"
)

type goingFixture struct {
	t      *testing.T
	db     *gorm.DB
	svc    EventService
	pusher *fakePusher
	users  map[string]*model.User
}

func newGoingFixture(t *testing.T, names ...string) *goingFixture {
	t.Helper()
	db := testdb.New(t)
	f := &goingFixture{t: t, db: db, pusher: &fakePusher{}, users: map[string]*model.User{}}
	f.svc = NewEventService(db, repository.NewEventRepository(db), repository.NewFeedRepository(db), repository.NewReactionRepository(db), repository.NewNotificationRepository(db), f.pusher)
	for _, name := range names {
		f.users[name] = newTestUser(t, db, name)
	}
	return f
}

func (f *goingFixture) must(err error) {
	f.t.Helper()
	if err != nil {
		f.t.Fatal(err)
	}
}

func (f *goingFixture) orbit(from, to string, status model.OrbitStatus) {
	f.t.Helper()
	f.must(f.db.Create(&model.Orbit{OrbiterID: f.users[from].ID, OrbitedID: f.users[to].ID, Status: status}).Error)
}

func (f *goingFixture) create(owner string, start time.Time, repeat *dto.EventRepeat) string {
	f.t.Helper()
	e, err := f.svc.CreateEvent(f.t.Context(), &dto.CreateEventRequest{
		UserID: f.users[owner].ID, Title: "공연", Place: "잠실", StartAt: start, EndAt: start.Add(time.Hour), Visibility: model.VisibilityPublic, Repeat: repeat,
	})
	f.must(err)
	return e.ID
}

func (f *goingFixture) add(who, eventID string, going bool) {
	f.t.Helper()
	before := 30
	f.must(f.svc.CopyEvent(f.t.Context(), &dto.CopyEventRequest{ID: eventID, UserID: f.users[who].ID, Going: going, RemindBefore: &before}))
}

func (f *goingFixture) copyOf(who, eventID string) *model.Event {
	f.t.Helper()
	var e model.Event
	f.must(f.db.First(&e, "user_id = ? AND copied_from_id = ?", f.users[who].ID, eventID).Error)
	return &e
}

func (f *goingFixture) edit(owner, eventID string, scope dto.EventScope, change func(*dto.UpdateEventRequest)) {
	f.t.Helper()
	var e model.Event
	f.must(f.db.First(&e, "id = ?", eventID).Error)
	req := &dto.UpdateEventRequest{ID: eventID, UserID: f.users[owner].ID, Title: e.Title, Place: e.Place, StartAt: e.StartAt, EndAt: e.EndAt, Visibility: e.Visibility, RemindBefore: e.RemindBefore, Scope: scope}
	change(req)
	_, err := f.svc.UpdateEvent(f.t.Context(), req)
	f.must(err)
}

// notices는 who가 받은 알림의 종류를 정렬해 돌려준다.
func (f *goingFixture) notices(who string) []string {
	f.t.Helper()
	list, err := repository.NewNotificationRepository(f.db).FindList(f.t.Context(), f.users[who].ID, dto.PageQuery{}, 100)
	f.must(err)
	got := []string{}
	for _, n := range list {
		if n.EventTitle == "" {
			f.t.Errorf("일정 이름이 없는 알림: %+v", n)
		}
		got = append(got, n.Type)
	}
	slices.Sort(got)
	return got
}

func (f *goingFixture) equal(what string, got, want any) {
	f.t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		f.t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func TestWhoSeesAttendees(t *testing.T) {
	f := newGoingFixture(t, "owner", "going", "secret", "fan", "pending", "stranger", "banned")
	f.orbit("fan", "going", model.OrbitStatusAccepted)
	f.orbit("fan", "secret", model.OrbitStatusAccepted)
	f.orbit("pending", "going", model.OrbitStatusPending)
	event := f.create("owner", time.Now().Add(48*time.Hour), nil)
	f.add("going", event, true)
	f.add("banned", event, true)
	f.add("secret", event, false) // 나만 보기로 추가
	f.must(f.db.Model(f.users["banned"]).Update("user_status", model.UserStatusSuspended).Error)

	for viewer, want := range map[string]string{
		"owner": "[going]", "fan": "[going]", // 올린 사람과 Orbit한 사람
		"pending": "[]", "stranger": "[]", "": "[]", // 인원수만
		"going": "[]", // 나는 따로 표시한다
	} {
		id := ""
		if viewer != "" {
			id = f.users[viewer].ID
		}
		detail, err := f.svc.GetEvent(t.Context(), event, id)
		f.must(err)
		names := []string{}
		for _, p := range detail.GoingPeople {
			names = append(names, p.Username)
		}
		f.equal(viewer+"가 보는 사람", names, want)
		f.equal(viewer+"가 보는 인원", detail.GoingCount, 1)
		f.equal(viewer+" 참여", detail.IsGoing, viewer == "going")
	}
	detail, err := f.svc.GetEvent(t.Context(), event, f.users["secret"].ID)
	f.must(err)
	f.equal("나만 보기로 추가", fmt.Sprint(detail.IsCopied, detail.IsGoing), "true false")

	// 차단한 사람은 보이지 않는다.
	f.must(f.db.Create(&model.Block{BlockerID: f.users["going"].ID, BlockedID: f.users["fan"].ID}).Error)
	detail, err = f.svc.GetEvent(t.Context(), event, f.users["fan"].ID)
	f.must(err)
	f.equal("차단한 사람", len(detail.GoingPeople), 0)
}

func TestGoingNotifiesOwnerOnce(t *testing.T) {
	f := newGoingFixture(t, "owner", "me")
	event := f.create("owner", time.Now().Add(48*time.Hour), nil)

	f.add("me", event, false)
	f.equal("나만 보기", f.notices("owner"), []string{})
	f.add("me", event, true)
	f.add("me", event, true)
	f.equal("간다고 함", f.notices("owner"), []string{"event_going"})
	f.add("me", event, false)
	f.equal("나만 보기로 바꿈", f.notices("owner"), []string{})

	f.add("me", event, true)
	for range 2 { // 이미 뺐어도 성공한다
		f.must(f.svc.RemoveCopy(t.Context(), event, f.users["me"].ID))
	}
	f.equal("뺀 뒤", f.notices("owner"), []string{})
	detail, err := f.svc.GetEvent(t.Context(), event, f.users["me"].ID)
	f.must(err)
	f.equal("뺀 뒤 상태", fmt.Sprint(detail.IsCopied, detail.IsGoing, detail.GoingCount), "false false 0")

	if err := f.svc.CopyEvent(t.Context(), &dto.CopyEventRequest{ID: event, UserID: f.users["owner"].ID, Going: true}); !errors.Is(err, errcode.CopyOwnEvent) {
		t.Errorf("내 일정: err = %v", err)
	}
}

func TestChangesReachCopies(t *testing.T) {
	f := newGoingFixture(t, "owner", "follows", "edited", "blocked")
	start := time.Now().Add(48 * time.Hour).Truncate(time.Second)
	event := f.create("owner", start, nil)
	for _, who := range []string{"follows", "edited", "blocked"} {
		f.add(who, event, true)
	}
	// edited는 자기 달력의 시작 시각만 직접 고쳤다.
	own := start.Add(-time.Hour)
	f.must(f.db.Model(f.copyOf("edited", event)).Update("start_at", own).Error)
	f.must(f.db.Create(&model.Block{BlockerID: f.users["owner"].ID, BlockedID: f.users["blocked"].ID}).Error)

	f.edit("owner", event, dto.EventScopeThis, func(r *dto.UpdateEventRequest) { r.Title = "새 이름" })
	f.equal("이름만 바꿈", f.notices("follows"), []string{})

	later := start.Add(3 * time.Hour)
	f.edit("owner", event, dto.EventScopeThis, func(r *dto.UpdateEventRequest) {
		r.StartAt, r.EndAt, r.Place = later, later.Add(time.Hour), "고척"
	})
	c := f.copyOf("follows", event)
	f.equal("따라간 시간", c.StartAt.Equal(later) && c.EndAt.Equal(later.Add(time.Hour)), true)
	f.equal("따라간 장소", c.Place, "고척")
	f.equal("다시 정한 알림", c.RemindAt != nil && c.RemindAt.Equal(later.Add(-30*time.Minute)), true)
	c = f.copyOf("edited", event)
	f.equal("직접 고친 시간", c.StartAt.Equal(own), true)
	f.equal("고치지 않은 장소", c.Place, "고척")
	c = f.copyOf("blocked", event)
	f.equal("차단된 사람의 장소", c.Place, "잠실")
	f.equal("알림", []any{f.notices("follows"), f.notices("edited"), f.notices("blocked")}, "[[event_changed] [event_changed] []]")
	f.equal("푸시", f.pusher.notices, []string{"event_changed 새 이름 2"})

	// 비공개로 바꾸면서 시간을 바꾸면 새 시간을 알려 주지 않는다.
	f.edit("owner", event, dto.EventScopeThis, func(r *dto.UpdateEventRequest) { r.Visibility, r.StartAt = model.VisibilityPrivate, start })
	f.equal("비공개로 바꾼 뒤", f.copyOf("follows", event).StartAt.Equal(later), true)
}

func TestAllDayBecomesTimed(t *testing.T) {
	f := newGoingFixture(t, "owner", "me")
	day := time.Now().Add(72 * time.Hour).Truncate(time.Second)
	event := f.create("owner", day, nil)
	f.edit("owner", event, dto.EventScopeThis, func(r *dto.UpdateEventRequest) { r.EndAt = day.Add(24*time.Hour - time.Second) })
	morning := -540
	f.must(f.svc.CopyEvent(t.Context(), &dto.CopyEventRequest{ID: event, UserID: f.users["me"].ID, RemindBefore: &morning}))

	f.edit("owner", event, dto.EventScopeThis, func(r *dto.UpdateEventRequest) { r.EndAt = day.Add(time.Hour) })
	c := f.copyOf("me", event)
	f.equal("알림", c.RemindAt != nil && c.RemindAt.Equal(day.Add(-10*time.Minute)) && *c.RemindBefore == 10, true)
}

func TestCancelReachesCopies(t *testing.T) {
	f := newGoingFixture(t, "owner", "me")
	start := time.Date(2099, 1, 5, 9, 0, 0, 0, time.UTC)
	first := f.create("owner", start, &dto.EventRepeat{Freq: "daily", Until: "2099-01-07"})
	var series []model.Event
	f.must(f.db.Order("start_at").Find(&series, "user_id = ?", f.users["owner"].ID).Error)
	f.equal("반복", len(series), 3)
	for _, e := range series {
		f.add("me", e.ID, true)
	}
	past := f.create("owner", time.Now().Add(-5*time.Hour), nil)
	f.add("me", past, true)

	f.must(f.svc.DeleteEvent(t.Context(), &dto.DeleteEventRequest{ID: first, UserID: f.users["owner"].ID, Scope: dto.EventScopeFollowing}))
	f.must(f.svc.DeleteEvent(t.Context(), &dto.DeleteEventRequest{ID: past, UserID: f.users["owner"].ID, Scope: dto.EventScopeThis}))

	c := f.copyOf("me", first)
	f.equal("취소 표시", c.CanceledAt != nil && c.RemindAt == nil, true)
	f.equal("끝난 일정", f.copyOf("me", past).CanceledAt == nil, true)
	f.equal("알림", f.notices("me"), []string{"event_canceled", "event_canceled", "event_canceled"})
	f.equal("푸시는 한 번", f.pusher.notices, []string{"event_canceled 공연 1"})
	f.equal("올린 사람에게 남은 알림", f.notices("owner"), []string{})

	list, err := f.svc.GetEventsByMonth(t.Context(), &dto.GetEventsByMonthRequest{UserID: f.users["me"].ID, RequesterUserId: f.users["me"].ID, Year: 2099, Month: 1})
	f.must(err)
	f.equal("내 달력", len(list) == 3 && list[0].Canceled && *list[0].CopiedFromID == first, true)

	// 취소된 일정을 내 달력에서 지우면 알림도 사라진다.
	f.must(f.svc.DeleteEvent(t.Context(), &dto.DeleteEventRequest{ID: c.ID, UserID: f.users["me"].ID, Scope: dto.EventScopeThis}))
	f.equal("지운 뒤 알림", len(f.notices("me")), 2)
}
