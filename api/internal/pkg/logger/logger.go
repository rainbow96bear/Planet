package logger

import (
	"context"
	"log/slog"
	"os"
	"planet/internal/trace"
)

// New는 slog.Logger를 생성한다.
// 포맷은 JSON 고정 — Cloud Run(Cloud Logging)이 JSON 로그를 자동 파싱해서
// severity/필드 검색을 지원하기 때문. 로컬에서 보기 불편하면 `| jq` 등으로 확인.
func New() *slog.Logger {
	level := slog.LevelInfo
	if os.Getenv("LOG_LEVEL") == "debug" {
		level = slog.LevelDebug
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			// Cloud Logging은 "level"이 아니라 "severity" 필드로 로그 레벨을 인식한다.
			// 이 매핑이 없으면 Cloud Run 콘솔에서 ERROR/WARNING 필터링이 동작하지 않는다.
			if a.Key == slog.LevelKey {
				a.Key = "severity"
				lvl, _ := a.Value.Any().(slog.Level)
				switch {
				case lvl >= slog.LevelError:
					a.Value = slog.StringValue("ERROR")
				case lvl >= slog.LevelWarn:
					a.Value = slog.StringValue("WARNING")
				case lvl >= slog.LevelInfo:
					a.Value = slog.StringValue("INFO")
				default:
					a.Value = slog.StringValue("DEBUG")
				}
			}
			return a
		},
	})

	return slog.New(WithRequestID(handler))
}

// WithRequestID는 요청을 처리하며 남긴 로그에 요청 번호를 붙인다. ctx를 받는 slog 함수(ErrorContext 등)만 해당한다.
func WithRequestID(h slog.Handler) slog.Handler { return requestHandler{h} }

type requestHandler struct{ slog.Handler }

func (h requestHandler) Handle(ctx context.Context, r slog.Record) error {
	if req := trace.From(ctx); req != nil {
		r.AddAttrs(slog.String("request_id", req.ID))
	}
	return h.Handler.Handle(ctx, r)
}

func (h requestHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return requestHandler{h.Handler.WithAttrs(attrs)}
}

func (h requestHandler) WithGroup(name string) slog.Handler {
	return requestHandler{h.Handler.WithGroup(name)}
}
