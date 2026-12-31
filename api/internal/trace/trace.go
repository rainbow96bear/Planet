// Package trace는 요청 하나를 처리하는 동안의 기록을 context에 담아 끝까지 전달한다.
// 같은 요청에서 남긴 로그는 모두 같은 request_id를 가지므로, 번호 하나로 무슨 일이 있었는지 모아 볼 수 있다.
package trace

import (
	"context"
	"crypto/rand"
	"regexp"
	"sync/atomic"
	"time"
)

// Header로 웹 서버가 정한 번호를 받는다. 웹과 API의 로그가 같은 번호로 이어진다.
const Header = "X-Request-ID"

// 말로 불러 주거나 받아 적을 때 헷갈리는 글자(0 O 1 I L U)는 쓰지 않는다. web의 errorRef.ts와 같다.
const alphabet = "23456789ABCDEFGHJKMNPQRSTVWXYZ"

const idLength = 8

var validID = regexp.MustCompile(`^[2-9A-HJKMNP-TV-Z]{8}$`)

type Request struct {
	ID      string
	queries atomic.Int64
	dbTime  atomic.Int64
}

type key struct{}

// New는 id가 우리 형식이면 이어서 쓰고, 아니면 새 번호를 만든다.
func New(id string) *Request {
	if !validID.MatchString(id) {
		id = newID()
	}
	return &Request{ID: id}
}

func ValidID(id string) bool { return validID.MatchString(id) }

func newID() string {
	b := make([]byte, idLength)
	rand.Read(b) // 실패하지 않는다 (Go 1.24부터 보장)
	for i := range b {
		b[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(b)
}

func With(ctx context.Context, r *Request) context.Context { return context.WithValue(ctx, key{}, r) }

// From은 요청 밖에서 실행된 코드라면 nil을 반환한다.
func From(ctx context.Context) *Request {
	r, _ := ctx.Value(key{}).(*Request)
	return r
}

// AddQuery는 DB 조회 한 번을 기록한다.
func (r *Request) AddQuery(d time.Duration) {
	r.queries.Add(1)
	r.dbTime.Add(int64(d))
}

func (r *Request) DB() (queries int64, total time.Duration) {
	return r.queries.Load(), time.Duration(r.dbTime.Load())
}
