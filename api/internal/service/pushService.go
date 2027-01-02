package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"planet/internal/dto"
	"planet/internal/errcode"
	"planet/internal/model"
	"planet/internal/repository"
	"planet/internal/webpush"
	"sync"
	"time"
)

const (
	pushWorkers   = 8
	pushQueueSize = 1000
)

// PushMessage는 기기에 표시할 내용이다. 필드 이름은 web의 service-worker.ts와 맞춘다.
type PushMessage struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
	Tag   string `json:"tag"` // 같은 태그의 알림은 쌓이지 않고 바뀐다
}

// Pusher는 다른 서비스가 알림을 보낼 때 쓴다. 요청 처리를 늦추지 않도록 바로 돌아온다.
type Pusher interface {
	// PushFrom은 다른 사람의 행동(Orbit, 반응)을 알린다.
	// eventID는 일정에 대한 행동일 때만 있다.
	PushFrom(ctx context.Context, receiverID, actorID string, nType model.NotificationType, eventID string)
	// PushReminder는 내 일정이 곧 시작함을 알린다.
	PushReminder(ctx context.Context, event *model.Event, now time.Time)
	// PushEventNotice는 추가한 일정이 바뀌거나 취소됐음을 알린다. event는 원래 일정이다.
	PushEventNotice(ctx context.Context, receiverIDs []string, event *model.Event, nType model.NotificationType, now time.Time)
}

type PushService interface {
	Pusher
	GetSettings(ctx context.Context, userID string) (*dto.NotificationSettingsResponse, error)
	UpdateSettings(ctx context.Context, userID string, req *dto.UpdateNotificationSettingsRequest) error
	Subscribe(ctx context.Context, userID string, req *dto.SavePushSubscriptionRequest) error
	Unsubscribe(ctx context.Context, userID, endpoint string) error
	// Close는 대기 중인 알림을 마저 보내고 끝낸다. 이후에는 보낼 수 없다.
	Close(ctx context.Context)
}

// PushSender는 webpush.Client가 구현한다.
type PushSender interface {
	PublicKey() string
	Send(ctx context.Context, sub webpush.Subscription, payload []byte, opt webpush.Options) error
}

type pushJob struct {
	ctx         context.Context // 푸시가 실패해도 어느 요청에서 시작됐는지 알 수 있다
	receiverIDs []string        // 보낼 내용이 같은 사람들
	nType       model.NotificationType
	actorID     string      // 다른 사람의 행동일 때
	eventID     string      // 일정에 대한 행동일 때
	message     PushMessage // 일정 알림일 때
}

type pushService struct {
	pushRepo repository.PushRepository
	userRepo repository.UserRepository
	sender   PushSender // 푸시를 설정하지 않았으면 nil

	mu     sync.RWMutex
	closed bool
	jobs   chan pushJob
	wg     sync.WaitGroup
}

func NewPushService(pushRepo repository.PushRepository, userRepo repository.UserRepository, sender PushSender) PushService {
	s := &pushService{pushRepo: pushRepo, userRepo: userRepo, sender: sender, jobs: make(chan pushJob, pushQueueSize)}
	for range pushWorkers {
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			for job := range s.jobs {
				for _, receiverID := range job.receiverIDs {
					s.deliver(job.ctx, receiverID, job)
				}
			}
		}()
	}
	return s
}

func (s *pushService) Close(ctx context.Context) {
	s.mu.Lock()
	if !s.closed {
		s.closed = true
		close(s.jobs)
	}
	s.mu.Unlock()

	done := make(chan struct{})
	go func() { s.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-ctx.Done():
		slog.WarnContext(ctx, "push queue not drained before shutdown", "remaining", len(s.jobs))
	}
}

func (s *pushService) PushFrom(ctx context.Context, receiverID, actorID string, nType model.NotificationType, eventID string) {
	s.enqueue(ctx, pushJob{receiverIDs: []string{receiverID}, actorID: actorID, nType: nType, eventID: eventID})
}

func (s *pushService) PushReminder(ctx context.Context, event *model.Event, now time.Time) {
	s.enqueue(ctx, pushJob{receiverIDs: []string{event.UserID}, nType: model.NotificationTypeEventReminder, message: PushMessage{
		Title: event.Title,
		Body:  formatEventTime(event.StartAt, event.EndAt, now),
		URL:   "/?date=" + event.StartAt.In(kst).Format(time.DateOnly),
		Tag:   "event-" + event.ID,
	}})
}

func (s *pushService) PushEventNotice(ctx context.Context, receiverIDs []string, event *model.Event, nType model.NotificationType, now time.Time) {
	body := "취소됐습니다"
	if nType == model.NotificationTypeEventChanged {
		body = formatEventTime(event.StartAt, event.EndAt, now)
		if event.Place != "" {
			body += " · " + event.Place
		}
		body += " (변경됨)"
	}
	s.enqueue(ctx, pushJob{receiverIDs: receiverIDs, nType: nType, message: PushMessage{
		Title: event.Title,
		Body:  body,
		URL:   "/?date=" + event.StartAt.In(kst).Format(time.DateOnly),
		Tag:   "notice-" + event.ID, // 바뀐 뒤 취소되면 마지막 소식만 남긴다
	}})
}

func (s *pushService) enqueue(ctx context.Context, job pushJob) {
	if s.sender == nil {
		return
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return
	}
	job.ctx = context.WithoutCancel(ctx) // 요청이 끝나거나 서버가 멈추는 중이어도 마저 보낸다
	select {
	case s.jobs <- job:
	default:
		// 알림 목록에는 이미 남았으므로 요청을 막는 대신 푸시만 버린다.
		slog.ErrorContext(ctx, "push queue is full, dropped", "receivers", len(job.receiverIDs), "type", job.nType)
	}
}

func (s *pushService) deliver(ctx context.Context, receiverID string, job pushJob) {
	log := slog.With("receiver_id", receiverID, "type", job.nType)

	subs, err := s.pushRepo.FindByUserID(ctx, receiverID)
	if err != nil {
		log.ErrorContext(ctx, "push failed: subscriptions", "error", err)
		return
	}
	if len(subs) == 0 {
		return
	}
	receiver, err := s.userRepo.FindByUserId(ctx, receiverID)
	if err != nil {
		log.ErrorContext(ctx, "push failed: receiver", "error", err)
		return
	}
	if receiver.UserStatus != model.UserStatusActive || !wantsPush(&receiver, job.nType) {
		return
	}

	message := job.message
	if job.actorID != "" {
		actor, err := s.userRepo.FindByUserId(ctx, job.actorID)
		if err != nil {
			log.ErrorContext(ctx, "push failed: actor", "error", err)
			return
		}
		message = actorMessage(&actor, job.nType, job.eventID)
	}
	payload, err := json.Marshal(message)
	if err != nil {
		log.ErrorContext(ctx, "push failed: payload", "error", err)
		return
	}

	opt := webpush.Options{TTL: 24 * time.Hour}
	if job.nType == model.NotificationTypeEventReminder {
		// 늦게 도착한 일정 알림은 쓸모가 없다.
		opt = webpush.Options{TTL: 30 * time.Minute, Urgent: true}
	}
	for _, sub := range subs {
		err := s.sender.Send(ctx, webpush.Subscription{Endpoint: sub.Endpoint, P256dh: sub.P256dh, Auth: sub.Auth}, payload, opt)
		if errors.Is(err, webpush.ErrGone) {
			err = s.pushRepo.Delete(ctx, sub.UserID, sub.Endpoint)
		}
		if err != nil {
			log.WarnContext(ctx, "push failed", "subscription_id", sub.ID, "error", err)
		}
	}
}

func wantsPush(u *model.User, nType model.NotificationType) bool {
	switch nType {
	case model.NotificationTypeEventReminder, model.NotificationTypeEventChanged, model.NotificationTypeEventCanceled:
		return u.PushReminder
	case model.NotificationTypeReaction, model.NotificationTypeEventGoing, model.NotificationTypeComment:
		return u.PushReaction
	default:
		return u.PushOrbit
	}
}

func actorMessage(actor *model.User, nType model.NotificationType, eventID string) PushMessage {
	m := PushMessage{
		Title: actor.Nickname,
		URL:   "/@" + actor.Username,
		Tag:   string(nType) + "-" + actor.ID,
	}
	switch nType {
	case model.NotificationTypeOrbitRequested:
		m.Body, m.URL = "Orbit을 요청했습니다", "/orbiters"
	case model.NotificationTypeOrbitAccepted:
		m.Body = "Orbit 요청을 수락했습니다"
	case model.NotificationTypeOrbitEntered:
		m.Body = "나를 Orbit했습니다"
	case model.NotificationTypeReaction:
		m.Body, m.URL = "내 일정에 반응했습니다", "/events/"+eventID
	case model.NotificationTypeEventGoing:
		m.Body, m.URL = "내 일정에 간다고 했습니다", "/events/"+eventID
	}
	return m
}

// 한국은 서머타임이 없어 고정 오프셋으로 충분하다.
var kst = time.FixedZone("KST", 9*60*60)

// formatEventTime은 알림에 쓸 시각을 만든다. 예: 오늘 15:00, 내일 종일, 1월 3일 09:30
func formatEventTime(start, end, now time.Time) string {
	start, end, now = start.In(kst), end.In(kst), now.In(kst)
	day := start.Format("1월 2일")
	switch start.Format(time.DateOnly) {
	case now.Format(time.DateOnly):
		day = "오늘"
	case now.AddDate(0, 0, 1).Format(time.DateOnly):
		day = "내일"
	}
	if start.Format("15:04") == "00:00" && end.Format("15:04") == "23:59" {
		return day + " 종일"
	}
	return day + " " + start.Format("15:04")
}

func (s *pushService) GetSettings(ctx context.Context, userID string) (*dto.NotificationSettingsResponse, error) {
	u, err := s.userRepo.FindByUserId(ctx, userID)
	if err != nil {
		slog.ErrorContext(ctx, "failed to fetch notification settings", "user_id", userID, "error", err)
		return nil, err
	}
	res := &dto.NotificationSettingsResponse{Orbit: u.PushOrbit, Reaction: u.PushReaction, Reminder: u.PushReminder}
	if s.sender != nil {
		res.PushPublicKey = s.sender.PublicKey()
	}
	return res, nil
}

func (s *pushService) UpdateSettings(ctx context.Context, userID string, req *dto.UpdateNotificationSettingsRequest) error {
	columns := map[string]any{}
	for column, value := range map[string]*bool{
		"push_orbit":    req.Orbit,
		"push_reaction": req.Reaction,
		"push_reminder": req.Reminder,
	} {
		if value != nil {
			columns[column] = *value
		}
	}
	if len(columns) == 0 {
		return nil
	}
	if err := s.userRepo.UpdatePushSettings(ctx, userID, columns); err != nil {
		slog.ErrorContext(ctx, "failed to update notification settings", "user_id", userID, "error", err)
		return err
	}
	return nil
}

func (s *pushService) Subscribe(ctx context.Context, userID string, req *dto.SavePushSubscriptionRequest) error {
	sub := webpush.Subscription{Endpoint: req.Endpoint, P256dh: req.Keys.P256dh, Auth: req.Keys.Auth}
	if err := sub.Validate(); err != nil {
		slog.WarnContext(ctx, "rejected push subscription", "user_id", userID, "error", err)
		return errcode.PushUnsupported
	}
	if err := s.pushRepo.Save(ctx, &model.PushSubscription{
		UserID: userID, Endpoint: sub.Endpoint, P256dh: sub.P256dh, Auth: sub.Auth,
	}); err != nil {
		slog.ErrorContext(ctx, "failed to save push subscription", "user_id", userID, "error", err)
		return err
	}
	return nil
}

func (s *pushService) Unsubscribe(ctx context.Context, userID, endpoint string) error {
	if err := s.pushRepo.Delete(ctx, userID, endpoint); err != nil {
		slog.ErrorContext(ctx, "failed to delete push subscription", "user_id", userID, "error", err)
		return err
	}
	return nil
}
