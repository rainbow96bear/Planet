package database

import (
	"context"
	"log/slog"
	"planet/internal/trace"
	"regexp"
	"time"

	"gorm.io/gorm/logger"
)

// 이보다 오래 걸린 조회는 경고로 남긴다.
const slowQuery = 200 * time.Millisecond

// QueryLogger는 GORM의 기본 로거를 대신한다. 기본 로거는 SQL을 값까지 여러 줄로 출력해
// 일정 제목 같은 개인정보가 로그에 남고, 로그 한 건이 수십 줄로 쪼개진다.
//
// 조회 오류는 의미를 아는 서비스가 남기므로 여기서는 느린 조회만 남기고 시간을 잰다.
type QueryLogger struct{}

func (l QueryLogger) LogMode(logger.LogLevel) logger.Interface { return l }

func (QueryLogger) Info(ctx context.Context, msg string, _ ...any)  { slog.DebugContext(ctx, msg) }
func (QueryLogger) Warn(ctx context.Context, msg string, _ ...any)  { slog.WarnContext(ctx, msg) }
func (QueryLogger) Error(ctx context.Context, msg string, _ ...any) { slog.ErrorContext(ctx, msg) }

func (QueryLogger) Trace(ctx context.Context, begin time.Time, query func() (string, int64), _ error) {
	elapsed := time.Since(begin)
	if r := trace.From(ctx); r != nil {
		r.AddQuery(elapsed)
	}
	if elapsed >= slowQuery {
		sql, rows := query()
		slog.WarnContext(ctx, "slow query", "duration_ms", elapsed.Milliseconds(), "rows", rows, "sql", sql)
	}
}

// ParamsFilter는 GORM이 SQL을 글로 만들 때 부른다. 값을 빼고 자리만 남긴다.
func (QueryLogger) ParamsFilter(_ context.Context, sql string, _ ...any) (string, []any) {
	return placeholder.ReplaceAllString(sql, "?"), nil
}

var placeholder = regexp.MustCompile(`\$\d+`)

// GORM은 Scan을 쓸 때만 이 전역 함수로 SQL을 만든다. 여기에도 걸어야 값이 남지 않는다.
func init() { logger.RecorderParamsFilter = QueryLogger{}.ParamsFilter }
