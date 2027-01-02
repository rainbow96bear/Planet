package service

import (
	"testing"
	"time"

	"planet/internal/dto"
	"planet/internal/model"
	"planet/internal/repository"
	"planet/internal/testdb"
)

func TestSetCompletionIsIdempotent(t *testing.T) {
	db := testdb.New(t)
	events := repository.NewEventRepository(db)
	svc := NewEventService(db, events, repository.NewFeedRepository(db), repository.NewReactionRepository(db), repository.NewNotificationRepository(db), &fakePusher{})

	user := &model.User{Username: "owner", Nickname: "owner"}
	if err := db.Create(user).Error; err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	created, err := svc.CreateEvent(t.Context(), &dto.CreateEventRequest{UserID: user.ID, Title: "t", StartAt: start, EndAt: start.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}

	for _, step := range []struct {
		userID    string
		completed bool
		wantErr   bool
		wantDone  bool
		wantFeeds int64
	}{
		{user.ID, true, false, true, 1},
		{user.ID, true, false, true, 1}, // 두 번 보내도 그대로
		{"someone-else", false, true, true, 1},
		{user.ID, false, false, false, 0},
		{user.ID, false, false, false, 0},
	} {
		err := svc.SetCompletion(t.Context(), &dto.SetCompletionRequest{ID: created.ID, UserID: step.userID, IsCompleted: &step.completed})
		if (err != nil) != step.wantErr {
			t.Fatalf("%+v: err = %v", step, err)
		}
		event, err := events.GetEventByID(t.Context(), created.ID)
		if err != nil {
			t.Fatal(err)
		}
		var feeds int64
		if err := db.Model(&model.Feed{}).Where("type = ?", model.EventCompleted).Count(&feeds).Error; err != nil {
			t.Fatal(err)
		}
		if event.IsCompleted != step.wantDone || feeds != step.wantFeeds {
			t.Fatalf("%+v: done = %v, feeds = %d", step, event.IsCompleted, feeds)
		}
	}
}
