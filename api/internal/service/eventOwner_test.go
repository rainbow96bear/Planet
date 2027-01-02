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

func TestChangeOthersEvent(t *testing.T) {
	f := newSafetyFixture(t, "owner", "other")
	svc := NewEventService(f.db, repository.NewEventRepository(f.db), repository.NewFeedRepository(f.db), repository.NewReactionRepository(f.db), repository.NewNotificationRepository(f.db), &fakePusher{})
	private := &model.Event{UserID: f.ids["owner"], Title: "비밀", StartAt: time.Now(), EndAt: time.Now().Add(time.Hour), Visibility: model.VisibilityPrivate}
	f.create(t, private)

	done := true
	for name, c := range map[string]struct {
		id, user string
		want     error
	}{
		"공개된 남의 일정":    {f.publicEvent(t, "owner"), "other", errcode.NotEventOwner},
		"볼 수 없는 남의 일정": {private.ID, "other", errcode.EventNotFound}, // 있다는 사실도 알리지 않는다
		"없는 일정":        {"00000000-0000-4000-8000-000000000000", "owner", errcode.EventNotFound},
		"형식이 틀린 ID":    {"abc", "owner", errcode.EventNotFound},
	} {
		user := f.ids[c.user]
		if err := svc.DeleteEvent(t.Context(), &dto.DeleteEventRequest{ID: c.id, UserID: user}); !errors.Is(err, c.want) {
			t.Errorf("%s 삭제 err = %v, want %v", name, err, c.want)
		}
		if _, err := svc.UpdateEvent(t.Context(), &dto.UpdateEventRequest{ID: c.id, UserID: user, Title: "x"}); !errors.Is(err, c.want) {
			t.Errorf("%s 수정 err = %v, want %v", name, err, c.want)
		}
		if err := svc.SetCompletion(t.Context(), &dto.SetCompletionRequest{ID: c.id, UserID: user, IsCompleted: &done}); !errors.Is(err, c.want) {
			t.Errorf("%s 완료 err = %v, want %v", name, err, c.want)
		}
	}
	if err := svc.DeleteEvent(t.Context(), &dto.DeleteEventRequest{ID: private.ID, UserID: f.ids["owner"]}); err != nil {
		t.Errorf("내 일정 삭제 err = %v", err)
	}
}
