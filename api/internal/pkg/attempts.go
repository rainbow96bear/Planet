package pkg

import (
	"sync"
	"time"
)

// Attempts는 정해진 시간 안의 시도 횟수를 제한한다.
// 메모리에 저장하므로 서버가 여러 대면 대수만큼 허용 횟수가 늘어난다.
type Attempts struct {
	max    int
	window time.Duration
	now    func() time.Time

	mu      sync.Mutex
	entries map[string]attempt
}

type attempt struct {
	count   int
	resetAt time.Time
}

// maxAttemptKeys를 넘으면 지난 기록을 정리해 메모리가 계속 늘지 않게 한다.
const maxAttemptKeys = 10_000

func NewAttempts(max int, window time.Duration) *Attempts {
	return &Attempts{max: max, window: window, now: time.Now, entries: map[string]attempt{}}
}

// Take는 시도를 한 번 기록하고, 허용 횟수 안이면 true를 반환한다.
// 결과를 알기 전에 먼저 세므로 동시에 여러 번 보내도 제한을 넘을 수 없다.
func (a *Attempts) Take(key string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	now := a.now()
	if len(a.entries) >= maxAttemptKeys {
		for k, e := range a.entries {
			if !now.Before(e.resetAt) {
				delete(a.entries, k)
			}
		}
	}

	e, ok := a.entries[key]
	if !ok || !now.Before(e.resetAt) {
		e = attempt{resetAt: now.Add(a.window)}
	}
	if e.count >= a.max {
		return false
	}
	e.count++
	a.entries[key] = e
	return true
}

// Reset은 성공했을 때 기록을 지운다.
func (a *Attempts) Reset(key string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.entries, key)
}
