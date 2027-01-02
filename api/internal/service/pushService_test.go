package service

import (
	"context"
	"encoding/json"
	"fmt"
	"planet/internal/dto"
	"planet/internal/model"
	"planet/internal/repository"
	"planet/internal/testdb"
	"planet/internal/webpush"
	"sync"
	"testing"
	"time"

	"gorm.io/gorm"
)

type fakePusher struct{ reminders, notices []string }

func (*fakePusher) PushFrom(context.Context, string, string, model.NotificationType, string) {}
func (p *fakePusher) PushEventNotice(_ context.Context, receivers []string, e *model.Event, n model.NotificationType, _ time.Time) {
	p.notices = append(p.notices, fmt.Sprint(n, " ", e.Title, " ", len(receivers)))
}
func (p *fakePusher) PushReminder(_ context.Context, e *model.Event, _ time.Time) {
	p.reminders = append(p.reminders, e.Title)
}

// fakeSender는 보낸 내용을 "주소: 제목 | 본문 | 이동할 곳"으로 모은다.
type fakeSender struct {
	mu   sync.Mutex
	sent []string
	gone string
}

func (*fakeSender) PublicKey() string { return "public" }
func (f *fakeSender) Send(_ context.Context, sub webpush.Subscription, payload []byte, _ webpush.Options) error {
	if sub.Endpoint == f.gone {
		return webpush.ErrGone
	}
	var m PushMessage
	if err := json.Unmarshal(payload, &m); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, fmt.Sprintf("%s: %s | %s | %s", sub.Endpoint, m.Title, m.Body, m.URL))
	return nil
}

func newTestUser(t *testing.T, db *gorm.DB, name string) *model.User {
	t.Helper()
	u := &model.User{Username: name, Nickname: name}
	if err := db.Create(u).Error; err != nil {
		t.Fatal(err)
	}
	return u
}

func TestPushDelivery(t *testing.T) {
	db := testdb.New(t)
	users, subs := repository.NewUserRepository(db), repository.NewPushRepository(db)
	me, friend := newTestUser(t, db, "me"), newTestUser(t, db, "friend")
	for _, endpoint := range []string{"phone", "old"} {
		if err := subs.Save(t.Context(), &model.PushSubscription{UserID: me.ID, Endpoint: endpoint}); err != nil {
			t.Fatal(err)
		}
	}
	// push는 행동을 한 뒤 실제로 전송된 것을 돌려준다.
	push := func(act func(PushService)) []string {
		t.Helper()
		sender := &fakeSender{gone: "old"}
		svc := NewPushService(subs, users, sender)
		act(svc)
		svc.Close(context.Background())
		return sender.sent
	}
	expect := func(got []string, want ...string) {
		t.Helper()
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("sent %q, want %q", got, want)
		}
	}
	react := func(s PushService) {
		s.PushFrom(t.Context(), me.ID, friend.ID, model.NotificationTypeReaction, "event-id")
	}

	expect(push(react), "phone: friend | 내 일정에 반응했습니다 | /events/event-id")
	if left, _ := subs.FindByUserID(t.Context(), me.ID); len(left) != 1 {
		t.Errorf("gone subscription was kept: %d", len(left))
	}

	// 끈 종류만 오지 않는다. 지정하지 않은 종류는 바뀌지 않는다.
	off := false
	expect(push(func(s PushService) {
		if err := s.UpdateSettings(t.Context(), me.ID, &dto.UpdateNotificationSettingsRequest{Reaction: &off}); err != nil {
			t.Fatal(err)
		}
		if got, err := s.GetSettings(t.Context(), me.ID); err != nil || *got != (dto.NotificationSettingsResponse{Orbit: true, Reminder: true, PushPublicKey: "public"}) {
			t.Errorf("settings = %+v, %v", got, err)
		}
		react(s)
		s.PushFrom(t.Context(), me.ID, friend.ID, model.NotificationTypeOrbitRequested, "")
	}), "phone: friend | Orbit을 요청했습니다 | /orbiters")

	db.Model(me).Update("user_status", model.UserStatusSuspended)
	expect(push(func(s PushService) { s.PushFrom(t.Context(), me.ID, friend.ID, model.NotificationTypeOrbitEntered, "") }))

	// 푸시를 설정하지 않은 서버에서도, 끝난 뒤에 불러도 문제가 없어야 한다.
	disabled := NewPushService(subs, users, nil)
	react(disabled)
	disabled.Close(context.Background())
	expect(push(func(s PushService) { s.Close(context.Background()); react(s) }))
}

func TestPushSubscriptionOwnership(t *testing.T) {
	db := testdb.New(t)
	subs := repository.NewPushRepository(db)
	a, b := newTestUser(t, db, "a"), newTestUser(t, db, "b")
	save := func(user *model.User, endpoint string) {
		t.Helper()
		if err := subs.Save(t.Context(), &model.PushSubscription{UserID: user.ID, Endpoint: endpoint}); err != nil {
			t.Fatal(err)
		}
	}
	endpoints := func(user *model.User) int {
		list, err := subs.FindByUserID(t.Context(), user.ID)
		if err != nil {
			t.Fatal(err)
		}
		return len(list)
	}

	// 같은 브라우저에서 계정을 바꾸면 이전 계정의 알림은 오지 않아야 한다.
	save(a, "browser")
	save(b, "browser")
	if endpoints(a) != 0 || endpoints(b) != 1 {
		t.Errorf("a = %d, b = %d", endpoints(a), endpoints(b))
	}
	// 남의 구독은 지울 수 없다.
	if err := subs.Delete(t.Context(), a.ID, "browser"); err != nil || endpoints(b) != 1 {
		t.Errorf("err = %v, b = %d", err, endpoints(b))
	}
	for i := range 12 {
		save(a, fmt.Sprint("device", i))
	}
	if endpoints(a) != 10 || endpoints(b) != 1 {
		t.Errorf("a = %d, b = %d", endpoints(a), endpoints(b))
	}
}

func TestReminders(t *testing.T) {
	db := testdb.New(t)
	events, notifications := repository.NewEventRepository(db), repository.NewNotificationRepository(db)
	eventSvc := NewEventService(db, events, repository.NewFeedRepository(db), repository.NewReactionRepository(db), notifications, &fakePusher{})
	me, friend := newTestUser(t, db, "me"), newTestUser(t, db, "friend")
	now := time.Now()
	minutes := func(n int) *int { return &n }
	create := func(title string, startIn time.Duration, before *int) string {
		t.Helper()
		e, err := eventSvc.CreateEvent(t.Context(), &dto.CreateEventRequest{UserID: me.ID, Title: title, StartAt: now.Add(startIn), EndAt: now.Add(startIn + time.Hour), Visibility: model.VisibilityPublic, RemindBefore: before})
		if err != nil {
			t.Fatal(err)
		}
		return e.ID
	}
	// due는 after만큼 지난 시점에 새로 알린 일정을 돌려준다.
	due := func(after time.Duration) string {
		t.Helper()
		p := &fakePusher{}
		if err := NewReminderService(db, events, notifications, p).SendDue(context.Background(), now.Add(after)); err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(p.reminders)
	}
	expect := func(got, want string) {
		t.Helper()
		if got != want {
			t.Errorf("reminded %s, want %s", got, want)
		}
	}

	meeting := create("meeting", time.Hour, minutes(10))
	create("silent", time.Hour, nil)
	create("already passed", 5*time.Minute, minutes(10))
	done := create("done", time.Hour, minutes(10))
	deleted := create("deleted", time.Hour, minutes(10))
	create("after start", 0, minutes(-30))
	completed := true
	if err := eventSvc.SetCompletion(t.Context(), &dto.SetCompletionRequest{ID: done, UserID: me.ID, IsCompleted: &completed}); err != nil {
		t.Fatal(err)
	}
	if err := eventSvc.DeleteEvent(t.Context(), &dto.DeleteEventRequest{ID: deleted, UserID: me.ID}); err != nil {
		t.Fatal(err)
	}

	expect(due(29*time.Minute), "[]")
	expect(due(30*time.Minute), "[after start]")
	expect(due(49*time.Minute), "[]")
	expect(due(50*time.Minute), "[meeting]")
	expect(due(51*time.Minute), "[]") // 같은 알림을 두 번 보내지 않는다

	// 시간을 미루면 새 시각에 다시 알린다. 알림 목록에는 하나만 남는다.
	if _, err := eventSvc.UpdateEvent(t.Context(), &dto.UpdateEventRequest{ID: meeting, UserID: me.ID, Title: "moved", StartAt: now.Add(3 * time.Hour), EndAt: now.Add(4 * time.Hour), Visibility: model.VisibilityPublic, RemindBefore: minutes(60)}); err != nil {
		t.Fatal(err)
	}
	expect(due(119*time.Minute), "[]")
	expect(due(120*time.Minute), "[moved]")
	if list, err := notifications.FindList(t.Context(), me.ID, dto.PageQuery{}, 30); err != nil || len(list) != 2 {
		t.Errorf("notifications = %d, %v", len(list), err)
	}

	// 서버가 꺼져 있었다면 시작 전인 것만 늦게라도 알린다.
	create("started long ago", 5*time.Hour, minutes(10))
	create("not started", 7*time.Hour, minutes(120))
	expect(due(6*time.Hour), "[not started]")

	// 일정을 지우면 알림도 지운다.
	if err := eventSvc.DeleteEvent(t.Context(), &dto.DeleteEventRequest{ID: meeting, UserID: me.ID}); err != nil {
		t.Fatal(err)
	}
	if list, _ := notifications.FindList(t.Context(), me.ID, dto.PageQuery{}, 30); len(list) != 2 {
		t.Errorf("notifications after delete = %d", len(list))
	}

	// 알림 설정은 공개 일정이라도 본인에게만 보인다.
	local := now.In(kst)
	for viewer, visible := range map[string]bool{me.ID: true, friend.ID: false, "": false} {
		list, err := eventSvc.GetEventsByMonth(t.Context(), &dto.GetEventsByMonthRequest{UserID: me.ID, RequesterUserId: viewer, Year: local.Year(), Month: int(local.Month())})
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, e := range list {
			found = found || e.RemindBefore != nil
		}
		if len(list) > 0 && found != visible {
			t.Errorf("viewer %q sees reminder = %v", viewer, found)
		}
	}
}

func TestRemindersAreClaimedOnce(t *testing.T) {
	db := testdb.New(t)
	events := repository.NewEventRepository(db)
	me := newTestUser(t, db, "me")
	now, before := time.Now(), 0
	const total = 250 // 한 번에 꺼내는 수보다 많게
	for i := range total {
		if err := db.Create(&model.Event{UserID: me.ID, Title: fmt.Sprint(i), StartAt: now, EndAt: now.Add(time.Hour), RemindBefore: &before, RemindAt: &now}).Error; err != nil {
			t.Fatal(err)
		}
	}
	// 서버가 두 대인 상황
	pushers := []*fakePusher{{}, {}}
	var wg sync.WaitGroup
	for _, p := range pushers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := NewReminderService(db, events, repository.NewNotificationRepository(db), p).SendDue(context.Background(), now.Add(time.Second)); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	seen := map[string]bool{}
	for _, title := range append(pushers[0].reminders, pushers[1].reminders...) {
		if seen[title] {
			t.Errorf("%s reminded twice", title)
		}
		seen[title] = true
	}
	if len(seen) != total {
		t.Errorf("reminded %d, want %d", len(seen), total)
	}
}

func TestFormatEventTime(t *testing.T) {
	at := func(s string) time.Time {
		v, err := time.ParseInLocation("2006-01-02 15:04", s, kst)
		if err != nil {
			t.Fatal(err)
		}
		return v.UTC() // 서버의 시간대와 상관없이 한국 시간으로 표시해야 한다
	}
	now := at("2026-12-31 21:00")
	for _, c := range [][3]string{
		{"2026-12-31 21:10", "2026-12-31 22:00", "오늘 21:10"},
		{"2027-01-01 08:30", "2027-01-01 09:00", "내일 08:30"},
		{"2027-01-01 00:00", "2027-01-01 23:59", "내일 종일"},
		{"2027-01-03 09:00", "2027-01-03 10:00", "1월 3일 09:00"},
	} {
		if got := formatEventTime(at(c[0]), at(c[1]), now); got != c[2] {
			t.Errorf("%s: %q, want %q", c[0], got, c[2])
		}
	}
}
