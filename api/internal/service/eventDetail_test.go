package service

import (
	"errors"
	"planet/internal/dto"
	"planet/internal/errcode"
	"planet/internal/model"
	"planet/internal/repository"
	"planet/internal/testdb"
	"sync"
	"testing"
	"time"
)

func TestEventDetailAndCopy(t *testing.T) {
	db := testdb.New(t)
	svc := NewEventService(db, repository.NewEventRepository(db), repository.NewFeedRepository(db), repository.NewReactionRepository(db), repository.NewNotificationRepository(db), &fakePusher{})
	owner, friend, stranger := newTestUser(t, db, "owner"), newTestUser(t, db, "friend"), newTestUser(t, db, "stranger")
	if err := db.Create(&model.Orbit{OrbiterID: friend.ID, OrbitedID: owner.ID, Status: model.OrbitStatusAccepted}).Error; err != nil {
		t.Fatal(err)
	}
	start, ten := time.Now().Add(48*time.Hour), 10
	ids := map[model.Visibility]string{}
	for _, v := range []model.Visibility{model.VisibilityPrivate, model.VisibilityOrbiters, model.VisibilityPublic} {
		e, err := svc.CreateEvent(t.Context(), &dto.CreateEventRequest{UserID: owner.ID, Title: string(v), StartAt: start, EndAt: start.Add(time.Hour), Visibility: v, RemindBefore: &ten})
		if err != nil {
			t.Fatal(err)
		}
		ids[v] = e.ID
	}

	for _, c := range []struct {
		viewer  string
		id      string
		private bool
		orbit   bool
	}{{"owner", owner.ID, true, true}, {"friend", friend.ID, false, true}, {"stranger", stranger.ID, false, false}, {"guest", "", false, false}} {
		for v, id := range ids {
			want := v == model.VisibilityPublic || (v == model.VisibilityOrbiters && c.orbit) || (v == model.VisibilityPrivate && c.private)
			got, err := svc.GetEvent(t.Context(), id, c.id)
			if !want {
				if !errors.Is(err, errcode.EventNotFound) {
					t.Errorf("%s sees %s: %v", c.viewer, v, err)
				}
				continue
			}
			if err != nil {
				t.Errorf("%s cannot see %s: %v", c.viewer, v, err)
				continue
			}
			isOwner := c.id == owner.ID
			if got.OwnerUsername != "owner" || got.IsOwner != isOwner || (got.RemindBefore != nil) != isOwner {
				t.Errorf("%s: %+v", c.viewer, got)
			}
		}
	}
	for _, id := range []string{"nope", "00000000-0000-0000-0000-000000000000"} {
		if _, err := svc.GetEvent(t.Context(), id, ""); !errors.Is(err, errcode.EventNotFound) {
			t.Errorf("%s: %v", id, err)
		}
	}

	// 동시에 여러 번 눌러도 하나만 생긴다.
	cp := func(user *model.User, v model.Visibility) error {
		return svc.CopyEvent(t.Context(), &dto.CopyEventRequest{ID: ids[v], UserID: user.ID, RemindBefore: &ten})
	}
	var wg sync.WaitGroup
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := cp(friend, model.VisibilityOrbiters); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	var copies []model.Event
	db.Where("user_id = ?", friend.ID).Find(&copies)
	if len(copies) != 1 || copies[0].Visibility != model.VisibilityPrivate || copies[0].RemindAt == nil || copies[0].Title != "orbiters" {
		t.Fatalf("copies = %+v", copies)
	}
	if got, err := svc.GetEvent(t.Context(), ids[model.VisibilityOrbiters], friend.ID); err != nil || !got.IsCopied {
		t.Errorf("is_copied = %+v, %v", got, err)
	}

	// 지우면 다시 추가할 수 있다. 원래 일정에는 영향이 없다.
	if err := svc.DeleteEvent(t.Context(), &dto.DeleteEventRequest{ID: copies[0].ID, UserID: friend.ID}); err != nil {
		t.Fatal(err)
	}
	if got, err := svc.GetEvent(t.Context(), ids[model.VisibilityOrbiters], friend.ID); err != nil || got.IsCopied {
		t.Errorf("after delete = %+v, %v", got, err)
	}
	if err := cp(friend, model.VisibilityOrbiters); err != nil {
		t.Errorf("copy again: %v", err)
	}

	if err := cp(stranger, model.VisibilityOrbiters); !errors.Is(err, errcode.EventNotFound) {
		t.Errorf("copied an invisible event: %v", err)
	}
	if err := cp(owner, model.VisibilityPublic); !errors.Is(err, errcode.CopyOwnEvent) {
		t.Errorf("copied own event: %v", err)
	}
}
