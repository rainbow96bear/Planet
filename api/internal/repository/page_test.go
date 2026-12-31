package repository

import (
	"slices"
	"strconv"
	"testing"
	"time"

	"planet/internal/dto"
	"planet/internal/model"
	"planet/internal/testdb"
)

// 끝까지 이어 보면 모든 항목이 최신순으로 한 번씩만 나와야 한다.
func TestReadPages(t *testing.T) {
	db := testdb.New(t)
	create := func(v any) {
		t.Helper()
		if err := db.Create(v).Error; err != nil {
			t.Fatal(err)
		}
	}
	me, friend := &model.User{Username: "me", Nickname: "me"}, &model.User{Username: "friend", Nickname: "friend"}
	create(me)
	create(friend)
	create(&model.Orbit{OrbiterID: me.ID, OrbitedID: friend.ID, Status: model.OrbitStatusAccepted})

	const total = 25
	start := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	addEvent := func(i int) string {
		// 셋씩 같은 시각에 만들어, 시각만 비교하면 빠지는 항목이 생기게 한다.
		at := start.Add(time.Duration(i/3) * time.Minute)
		e := &model.Event{UserID: friend.ID, Title: strconv.Itoa(i), StartAt: at, EndAt: at, Visibility: model.VisibilityPublic}
		create(e)
		create(&model.Feed{BaseModel: model.BaseModel{CreatedAt: at}, ActorID: friend.ID, EventID: e.ID, Type: model.EventCreated})
		create(&model.Notification{BaseModel: model.BaseModel{CreatedAt: at}, ReceiverID: me.ID, ActorID: friend.ID, TargetID: e.ID, TargetType: model.NotificationTargetTypeEvent, Type: model.NotificationTypeReaction})
		return e.ID
	}
	var last string
	for i := range total {
		last = addEvent(i)
	}
	create(&model.Reaction{EventID: last, UserID: me.ID, Type: model.ReactionTypeLike})
	create(&model.Reaction{EventID: last, UserID: friend.ID, Type: model.ReactionTypeLike})

	type item struct {
		id string
		at time.Time
	}
	feeds, notifications := NewFeedRepository(db), NewNotificationRepository(db)
	feedItems := func(list []*dto.GetFeedResponse, err error) ([]item, error) {
		var items []item
		for _, f := range list {
			items = append(items, item{f.FeedID, f.CreatedAt})
		}
		return items, err
	}
	for name, find := range map[string]func(dto.PageQuery) ([]item, error){
		"피드": func(p dto.PageQuery) ([]item, error) { return feedItems(feeds.FindFeed(t.Context(), me.ID, p, 10)) },
		"탐색": func(p dto.PageQuery) ([]item, error) { return feedItems(feeds.FindExploreFeed(t.Context(), "", p, 10)) },
		"알림": func(p dto.PageQuery) ([]item, error) {
			list, err := notifications.FindList(t.Context(), me.ID, p, 10)
			var items []item
			for _, n := range list {
				items = append(items, item{n.ID, n.CreatedAt})
			}
			return items, err
		},
	} {
		var seen []item
		var page dto.PageQuery
		for range 5 {
			items, err := find(page)
			if err != nil {
				t.Fatal(name, err)
			}
			if len(seen) == 0 {
				addEvent(1000) // 보는 사이 새 항목이 생겨도 다음 쪽이 밀리지 않는다
			}
			seen = append(seen, items...)
			if len(items) < 10 {
				break
			}
			end := items[len(items)-1]
			page = dto.PageQuery{Before: &end.at, BeforeID: end.id}
		}
		ids := map[string]bool{}
		for _, i := range seen {
			ids[i.id] = true
		}
		if len(ids) != len(seen) {
			t.Errorf("%s: %d개 중 %d개가 중복", name, len(seen), len(seen)-len(ids))
		}
		if len(seen) < total {
			t.Errorf("%s: %d개만 보임, want %d 이상", name, len(seen), total)
		}
		if !slices.IsSortedFunc(seen, func(a, b item) int { return b.at.Compare(a.at) }) {
			t.Errorf("%s: 최신순이 아니다", name)
		}
	}

	list, err := feeds.FindFeed(t.Context(), me.ID, dto.PageQuery{}, 50)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(list, func(f *dto.GetFeedResponse) bool { return f.EventID == last })
	if f := list[i]; f.LikeCount != 2 || !f.IsLiked || f.CheerCount != 0 || f.IsCheered {
		t.Errorf("반응 = %+v", f)
	}
}

func TestNotificationList(t *testing.T) {
	db := testdb.New(t)
	create := func(v any) {
		t.Helper()
		if err := db.Create(v).Error; err != nil {
			t.Fatal(err)
		}
	}
	me, friend := &model.User{Username: "me", Nickname: "나"}, &model.User{Username: "friend", Nickname: "친구"}
	create(me)
	create(friend)
	event := &model.Event{UserID: me.ID, Title: "회의", StartAt: time.Now(), EndAt: time.Now()}
	deleted := &model.Event{UserID: me.ID, Title: "지움", StartAt: time.Now(), EndAt: time.Now()}
	create(event)
	create(deleted)
	notify := func(actor, target string, kind model.NotificationTargetType, nType model.NotificationType) {
		create(&model.Notification{ReceiverID: me.ID, ActorID: actor, TargetID: target, TargetType: kind, Type: nType})
	}
	notify(friend.ID, friend.ID, model.NotificationTargetTypeUser, model.NotificationTypeOrbitEntered)
	notify(friend.ID, event.ID, model.NotificationTargetTypeEvent, model.NotificationTypeReaction)
	notify(me.ID, event.ID, model.NotificationTargetTypeEvent, model.NotificationTypeEventReminder)
	notify(me.ID, event.ID, model.NotificationTargetTypeEvent, model.NotificationTypeEventHidden)
	notify(me.ID, deleted.ID, model.NotificationTargetTypeEvent, model.NotificationTypeEventReminder)
	if err := db.Delete(deleted).Error; err != nil {
		t.Fatal(err)
	}

	list, err := NewNotificationRepository(db).FindList(t.Context(), me.ID, dto.PageQuery{}, 10)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]*dto.GetNotificationsResponse{}
	for _, n := range list {
		got[n.Type] = n
	}
	if len(list) != 4 {
		t.Fatalf("알림 %d개, want 4 (지운 일정의 알림은 뺀다)", len(list))
	}
	if n := got["orbit_entered"]; n.EventID != "" || n.ActorNickname != "친구" {
		t.Errorf("orbit_entered = %+v", n)
	}
	if n := got["reaction"]; n.EventID != event.ID || n.EventTitle != "" {
		t.Errorf("reaction = %+v", n)
	}
	if n := got["event_reminder"]; n.EventTitle != "회의" || n.EventStartAt == nil || n.EventEndAt == nil {
		t.Errorf("event_reminder = %+v", n)
	}
	if n := got["event_hidden"]; n.EventTitle != "회의" || n.EventStartAt != nil {
		t.Errorf("event_hidden = %+v", n)
	}
}
