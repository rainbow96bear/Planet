package repository

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"planet/internal/dto"
	"planet/internal/model"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// newTestDB는 테스트마다 빈 스키마를 만든다. TEST_DATABASE_DSN이 없으면 건너뛴다.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN이 없어 DB 테스트를 건너뜁니다")
	}
	open := func(dsn string) *gorm.DB {
		db, err := gorm.Open(postgres.New(postgres.Config{DSN: dsn, PreferSimpleProtocol: true}), &gorm.Config{})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if conn, err := db.DB(); err == nil {
				_ = conn.Close()
			}
		})
		return db
	}

	schema := fmt.Sprintf("test_%d", time.Now().UnixNano())
	admin := open(dsn)
	if err := admin.Exec("CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Exec("DROP SCHEMA " + schema + " CASCADE") })

	db := open(dsn + " search_path=" + schema)
	if err := db.AutoMigrate(&model.User{}, &model.Task{}, &model.Orbit{}, &model.Feed{}, &model.Reaction{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestVisibility(t *testing.T) {
	db := newTestDB(t)
	create := func(v any) {
		t.Helper()
		if err := db.Create(v).Error; err != nil {
			t.Fatal(err)
		}
	}

	ids := map[string]string{"guest": ""}
	for _, name := range []string{"owner", "mutual", "follower", "followed", "stranger"} {
		u := &model.User{Username: name, Nickname: name}
		create(u)
		ids[name] = u.ID
	}
	orbit := func(from, to string) { create(&model.Orbit{OrbiterID: ids[from], OrbitedID: ids[to]}) }
	orbit("owner", "mutual")
	orbit("mutual", "owner")
	orbit("follower", "owner") // owner는 follower를 Orbit하지 않는다
	orbit("owner", "followed") // followed는 owner를 Orbit하지 않는다

	taskIDs := map[string]string{}
	start := time.Date(2027, 1, 10, 9, 0, 0, 0, kst)
	for _, v := range []model.Visibility{model.VisibilityPrivate, model.VisibilityMutual, model.VisibilityPublic} {
		task := &model.Task{UserID: ids["owner"], Title: string(v), StartAt: start, EndAt: start.Add(time.Hour), Visibility: v}
		create(task)
		create(&model.Feed{ActorID: ids["owner"], TaskID: task.ID, Type: model.TaskCreated})
		taskIDs[string(v)] = task.ID
	}

	tasks, feeds := NewTaskRepository(db), NewFeedRepository(db)
	all, shared, public := []string{"mutual", "private", "public"}, []string{"mutual", "public"}, []string{"public"}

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
			titles = append(titles, *f.TaskTitle)
		}
		return titles
	}

	tests := []struct {
		viewer  string
		profile []string // 프로필에서 보이는 일정
		orbit   []string // Orbit 캘린더와 피드에 보이는 일정
	}{
		{"owner", all, nil},
		{"mutual", shared, shared},
		{"follower", public, public},
		{"followed", public, nil},
		{"stranger", public, nil},
		{"guest", public, nil},
	}
	for _, tt := range tests {
		t.Run(tt.viewer, func(t *testing.T) {
			viewer := ids[tt.viewer]

			month, err := tasks.GetTasksByMonth(ids["owner"], 2027, 1, viewer)
			var titles []string
			for _, task := range month {
				titles = append(titles, task.Title)
			}
			check(t, "profile", titles, err, tt.profile)

			for title, id := range taskIDs {
				_, err := tasks.GetVisibleTask(id, viewer)
				if visible := slices.Contains(tt.profile, title); visible != (err == nil) {
					t.Errorf("GetVisibleTask(%s) err = %v, want visible = %v", title, err, visible)
				} else if !visible && !errors.Is(err, gorm.ErrRecordNotFound) {
					t.Errorf("GetVisibleTask(%s) err = %v, want ErrRecordNotFound", title, err)
				}
			}

			explore, err := feeds.FindExploreFeed(viewer, 20)
			check(t, "explore", feedTitles(explore), err, public)

			if viewer == "" {
				return // 아래 두 조회는 로그인해야 호출할 수 있다
			}
			schedules, err := tasks.GetOrbitSchedulesByMonth(viewer, 2027, 1)
			titles = nil
			for _, s := range schedules {
				titles = append(titles, s.Title)
			}
			check(t, "orbit calendar", titles, err, tt.orbit)

			feed, err := feeds.FindFeed(viewer, 20)
			check(t, "feed", feedTitles(feed), err, tt.orbit)
		})
	}

	t.Run("한쪽이 Orbit을 해제하면 바로 숨겨진다", func(t *testing.T) {
		if err := NewOrbitRepository(db).LeaveOrbit(nil, ids["owner"], ids["mutual"]); err != nil {
			t.Fatal(err)
		}
		feed, err := feeds.FindFeed(ids["mutual"], 20)
		check(t, "feed", feedTitles(feed), err, public)
	})

	t.Run("공개 범위를 지정하지 않으면 나만 보기", func(t *testing.T) {
		task := &model.Task{UserID: ids["owner"], Title: "default", StartAt: start, EndAt: start}
		create(task)
		saved, err := tasks.GetTaskByID(task.ID)
		if err != nil || saved.Visibility != model.VisibilityPrivate {
			t.Fatalf("visibility = %q, err = %v", saved.Visibility, err)
		}
	})
}
