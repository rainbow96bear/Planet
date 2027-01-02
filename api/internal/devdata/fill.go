package devdata

import (
	"context"
	"errors"
	"fmt"
	"planet/internal/constants"
	"planet/internal/model"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var kst = time.FixedZone("KST", 9*60*60)

// id는 같은 이름에 늘 같은 값을 준다. 그래서 서버를 여러 번 켜도 한 번만 들어가고,
// 고치거나 지운 일정을 되돌리지도 않는다(지운 일정도 행은 남아 있다).
func id(name ...string) string {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte("planet-test-data/"+strings.Join(name, "/"))).String()
}

// Fill은 없는 것만 넣는다. 일정의 날짜는 now가 속한 달과 날을 기준으로 정한다.
func Fill(ctx context.Context, db *gorm.DB, now time.Time) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		f := filler{tx: tx, now: now.In(kst)}
		if err := f.accounts(); err != nil {
			return err
		}
		return f.events()
	})
}

type filler struct {
	tx  *gorm.DB
	now time.Time
}

// add는 이미 있으면 넣지 않고 false를 준다.
func (f filler) add(row any) (bool, error) {
	res := f.tx.Clauses(clause.OnConflict{DoNothing: true}).Create(row)
	return res.RowsAffected > 0, res.Error
}

func (f filler) accounts() error {
	added := map[string]bool{}
	for _, a := range accounts {
		user := &model.User{
			BaseModel:       model.BaseModel{ID: id(a.username)},
			Username:        a.username,
			Nickname:        a.nickname,
			Provider:        model.ProviderTest,
			ProviderID:      a.username,
			OrbitApproval:   a.private,
			TermsVersion:    constants.CurrentTermsVersion,
			PrivacyVersion:  constants.CurrentPrivacyVersion,
			TermsAgreedAt:   &f.now,
			PrivacyAgreedAt: &f.now,
		}
		if a.banReason != "" {
			user.UserStatus, user.BanReason, user.BannedAt = model.UserStatusSuspended, a.banReason, &f.now
		}
		// 이미 넣은 계정만 건너뛴다. 아이디나 닉네임을 다른 계정이 쓰고 있으면 알려야 한다.
		res := f.tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "id"}}, DoNothing: true}).Create(user)
		if errors.Is(res.Error, gorm.ErrDuplicatedKey) {
			return fmt.Errorf("test account %s(%s): username or nickname is already taken: %w", a.username, a.nickname, res.Error)
		}
		if res.Error != nil {
			return res.Error
		}
		added[a.username] = res.RowsAffected > 0
	}

	for _, o := range orbits {
		// 직접 해제한 Orbit을 되살리지 않도록, 계정을 새로 넣을 때만 잇는다.
		if !added[o.from] && !added[o.to] {
			continue
		}
		if err := f.orbit(o.from, o.to, o.accepted); err != nil {
			return err
		}
	}
	return nil
}

func (f filler) orbit(from, to string, accepted bool) error {
	status, kind := model.OrbitStatusPending, model.NotificationTypeOrbitRequested
	if accepted {
		status, kind = model.OrbitStatusAccepted, model.NotificationTypeOrbitEntered
	}
	if _, err := f.add(&model.Orbit{OrbiterID: id(from), OrbitedID: id(to), Status: status}); err != nil {
		return err
	}
	return f.notify(to, from, kind, model.NotificationTargetTypeUser, id(from), f.now.Add(-time.Hour))
}

func (f filler) notify(to, from string, kind model.NotificationType, targetType model.NotificationTargetType, targetID string, at time.Time) error {
	_, err := f.add(&model.Notification{
		BaseModel:  model.BaseModel{CreatedAt: at},
		ReceiverID: id(to), ActorID: id(from), Type: kind, TargetType: targetType, TargetID: targetID,
	})
	return err
}

func (f filler) events() error {
	month := time.Date(f.now.Year(), f.now.Month(), 1, 0, 0, 0, 0, kst)
	for i, p := range monthly {
		days := []time.Time{month.AddDate(0, 0, p.day-1)}
		if p.weekly != nil {
			days = nil
			for d := month; d.Month() == month.Month(); d = d.AddDate(0, 0, 1) {
				if slices.Contains(p.weekly, d.Weekday()) {
					days = append(days, d)
				}
			}
		}
		// 탐색 화면에 한꺼번에 올린 것처럼 보이지 않게 올린 시각을 벌린다.
		if err := f.plan(p, days, month.Format("2006-01"), f.now.Add(-time.Duration(i+2)*time.Hour)); err != nil {
			return err
		}
	}

	today := time.Date(f.now.Year(), f.now.Month(), f.now.Day(), 0, 0, 0, 0, kst)
	for i, p := range daily {
		if err := f.plan(p, []time.Time{today}, today.Format(time.DateOnly), f.now.Add(-time.Duration(i+1)*10*time.Minute)); err != nil {
			return err
		}
	}

	start, before := f.now.Truncate(time.Minute).Add(reminderStart), remindBefore
	remindAt := start.Add(-remindBefore * time.Minute)
	_, err := f.add(&model.Event{
		BaseModel: model.BaseModel{ID: id(haru, reminderTitle, today.Format(time.DateOnly))},
		UserID:    id(haru), Title: reminderTitle, Visibility: private,
		StartAt: start, EndAt: start.Add(30 * time.Minute),
		RemindBefore: &before, RemindAt: &remindAt,
	})
	return err
}

// plan은 days마다 일정을 넣는다. period는 같은 계획을 다른 달이나 날에 또 넣을 수 있게 구분한다.
func (f filler) plan(p plan, days []time.Time, period string, postedAt time.Time) error {
	for i, day := range days {
		start, end := day, day.Add(24*time.Hour-time.Second)
		if p.start != "" {
			clock, err := time.Parse("15:04", p.start)
			if err != nil {
				return err
			}
			start = day.Add(time.Duration(clock.Hour())*time.Hour + time.Duration(clock.Minute())*time.Minute)
			end = start.Add(time.Duration(p.hours * float64(time.Hour)))
		}
		event := &model.Event{
			BaseModel: model.BaseModel{ID: id(p.owner, p.title, period, day.Format(time.DateOnly)), CreatedAt: postedAt},
			UserID:    id(p.owner), Title: p.title, Description: p.description, Visibility: p.visibility,
			Place: p.place, Link: p.link,
			StartAt: start, EndAt: end, IsCompleted: end.Before(f.now),
		}
		if p.weekly != nil {
			series := id(p.owner, p.title, period)
			event.SeriesID = &series
		}
		added, err := f.add(event)
		if err != nil {
			return err
		}
		if err := f.going(p, event.ID, postedAt.Add(10*time.Minute)); err != nil {
			return err
		}
		// 반복 일정은 앱에서 등록할 때처럼 첫 일정만 활동에 올린다.
		if !added || i > 0 {
			continue
		}
		if _, err := f.add(&model.Feed{
			BaseModel: model.BaseModel{CreatedAt: postedAt},
			ActorID:   id(p.owner), EventID: event.ID, Type: model.EventCreated,
		}); err != nil {
			return err
		}
		if err := f.react(p, event.ID, postedAt.Add(5*time.Minute)); err != nil {
			return err
		}
	}
	return nil
}

func (f filler) react(p plan, eventID string, at time.Time) error {
	for kind, people := range map[model.ReactionType][]string{model.ReactionTypeLike: p.likes, model.ReactionTypeCheer: p.cheers} {
		for _, who := range people {
			if _, err := f.add(&model.Reaction{EventID: eventID, UserID: id(who), Type: kind}); err != nil {
				return err
			}
			if err := f.notify(p.owner, who, model.NotificationTypeReaction, model.NotificationTargetTypeEvent, eventID, at); err != nil {
				return err
			}
		}
	}
	return nil
}

// going은 일정을 그 사람의 달력에 추가한다. 이전 버전에서 넣은 일정에도 더하며, 그사이 고치거나 지웠을 수 있어 지금 값을 읽는다.
func (f filler) going(p plan, eventID string, at time.Time) error {
	for _, who := range p.going {
		var source model.Event
		res := f.tx.Limit(1).Find(&source, "id = ?", eventID)
		if res.Error != nil || res.RowsAffected == 0 {
			return res.Error
		}
		added, err := f.add(&model.Event{
			BaseModel: model.BaseModel{ID: id(who, "going", eventID), CreatedAt: at},
			UserID:    id(who), Title: source.Title, Description: source.Description, Place: source.Place, Link: source.Link,
			StartAt: source.StartAt, EndAt: source.EndAt, IsCompleted: source.EndAt.Before(f.now),
			Visibility: private, CopiedFromID: &source.ID, Going: true,
		})
		if err != nil {
			return err
		}
		if !added {
			continue
		}
		if err := f.notify(p.owner, who, model.NotificationTypeEventGoing, model.NotificationTargetTypeEvent, eventID, at); err != nil {
			return err
		}
	}
	return nil
}
