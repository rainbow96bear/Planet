# 로깅 가이드

Planet 백엔드(Go)에서 로그를 남길 때 따르는 규칙: **패키지 선정**, **레이어 원칙**, **기록 양식**, **레벨 사용 기준**.

## 0. 로그 패키지

- **사용 패키지**: `log/slog` (Go 1.21+ 표준 라이브러리)
- **선정 이유**
  - 표준 라이브러리라 외부 의존성 추가 없이 바로 사용 가능
  - 구조화된 key-value 로깅(`slog.Info("msg", "key", value)`)이 언어 차원에서 지원되어 별도 래퍼가 필요 없음
  - `slog.NewJSONHandler`로 JSON 출력을 기본 제공 — Cloud Run(Cloud Logging)이 JSON 로그를 자동 파싱해서 필드 검색/필터링 지원
  - `slog.SetDefault`로 전역 로거를 한 번만 설정하면 패키지 함수(`slog.Info` 등)로 어디서든 동일한 설정을 사용
- **구성**: `internal/pkg/logger.New()`가 JSON 핸들러를 생성한다.
  - `LOG_LEVEL` 환경변수로 레벨 조정 (`debug` 지정 시 Debug까지, 기본은 Info 이상)
  - Cloud Logging이 인식하는 `severity` 필드로 slog의 `level`을 매핑 (`ERROR`/`WARNING`/`INFO`/`DEBUG`) — 이 매핑이 없으면 Cloud Run 콘솔의 심각도 필터가 동작하지 않음
  - `main.go`에서 앱 시작 시 `slog.SetDefault(logger.New())`로 한 번만 초기화

## 1. 레이어 원칙 — 어디에 로그를 남기나

| 레이어 | 로그 | 이유 |
|---|---|---|
| repository | ❌ | DB 에러를 그대로 위로 반환. 여기서 찍으면 service에서 같은 에러가 또 찍혀 중복됨 |
| **service** | ✅ 유일한 위치 | 비즈니스 판단(성공/실패, 권한, 데이터 정합성)이 일어나는 곳 |
| handler | ❌ | `middleware.LogRequests`가 요청마다 한 줄로 결과와 오류 코드를 남김 |

**동일 오류 중복 기록 방지 규칙**
- 하나의 에러는 그 에러를 "처리"하는 계층에서 딱 한 번만 로그한다. 처리한다는 건 로그를 남기고 그대로 반환하거나, 사용자용 메시지로 바꿔서 반환하는 것을 말한다.
- repository에서 발생한 에러가 service까지 그대로 올라오면 service에서 로그 + 반환. 이후 handler는 그 에러를 HTTP 상태코드로 변환만 하고 다시 로그하지 않는다.
- 새 코드에서 로그를 넣고 싶은데 이미 하위 계층에서 같은 에러를 반환받아 로그 없이 그대로 위로 넘기고 있다면, 그 지점(가장 처음 에러를 받는 service 메서드)에서만 로그하고 그 이후 계층에서는 추가하지 않는다.

## 2. 기록 양식

요청을 처리하는 코드에서는 이름 끝에 `Context`가 붙은 함수를 쓰고 `ctx`를 넘긴다. 그래야 `request_id`가 붙어 같은 요청의 로그를 모아 볼 수 있다. 서버 시작처럼 요청과 무관한 곳에서만 `slog.Info` 등을 쓴다.

```go
slog.레벨Context(ctx, "무엇을 하려다 성공/실패했는지", "관련_id", 값, ..., "error", err)
```

**규칙**
- 메시지는 영어 소문자, 동사 원형으로 작성한다. 예: `"failed to create event"`, `"login success"`, `"unauthorized delete attempt"`
- 필드 순서: 메시지 → 관련 엔티티 ID들 → (실패 시) 마지막에 `"error", err`
- 필드 이름은 프로젝트 전체에서 통일해서 재사용한다. 새로 만들지 말고 아래 표에서 고른다.

| 필드명 | 용도 |
|---|---|
| `error` | 에러 값 (항상 이 이름 사용, `err` 금지) |
| `user_id` | 요청/작업 주체의 사용자 ID |
| `requester_id` | 조회를 요청한 사람 (대상과 다를 때) |
| `receiver_id` / `actor_id` | 알림 등에서 받는 사람 / 행동한 사람 |
| `event_id`, `notification_id` 등 | 관련 리소스 ID |

**예시**

```go
// 실패
if err := s.eventRepo.CreateEvents(ctx, tx, events); err != nil {
	slog.ErrorContext(ctx, "failed to create event", "user_id", req.UserID, "error", err)
	return nil, err
}

// 성공 (error 필드 없음)
slog.InfoContext(ctx, "user created", "user_id", user.ID, "username", user.Username)
```

**절대 로그에 남기지 않는 것**: 비밀번호(평문/해시 모두), Access/Refresh Token 전체 값, OAuth Secret, 쿠키/세션 값, 그 외 개인정보.

## 3. 레벨별 사용 기준

| 레벨 | 언제 쓰나 | 예시 |
|---|---|---|
| **Error** | 시스템/인프라 실패. "우리 잘못" | DB 에러, 트랜잭션 실패, 외부 스토리지 I/O 실패, 토큰 생성 실패 |
| **Warn** | 복구는 되지만 주목할 상황 | 로그인 실패, 권한 위반, best-effort 작업 실패(실패해도 전체 흐름은 유지), 원인이 뭉뚱그려진 에러 |
| **Info** | 정상적이고 의미 있는 이벤트 (성공 시) | 회원가입, 로그인 성공, 생성/삭제/수정 성공, 서버 시작/종료 |
| **Debug** | 로컬 개발용 상세 정보 | 필요해질 때만 추가, 운영에서는 기본적으로 안 보임 |

**주의**: 고빈도 조회(피드/검색/알림 폴링)나 자주 반복되는 쓰기 액션(좋아요, 팔로우, 완료 토글)은 **성공 로그를 남기지 않는다** — Error/Warn만. 매번 찍으면 로그가 순식간에 노이즈가 된다. 가입·로그인·삭제처럼 드물고 감사 가치가 있는 액션만 성공까지 Info로 남긴다.

## 4. 자동으로 남는 로그

직접 쓰지 않아도 아래 로그는 남는다. 모두 JSON 한 줄이다.

| `msg` | 언제 | 볼 것 |
|---|---|---|
| `http request` | 요청이 끝날 때마다 | `route`, `status`, `latency_ms`, `db_ms`, `db_queries`, `code`, `error` |
| `slow query` | DB 조회가 0.2초를 넘을 때 | `duration_ms`, `sql` (값은 `?`로 가림) |
| `panic recovered` | 코드 버그로 처리가 멈췄을 때 | `stack` |
| `browser error` | 브라우저에서 오류가 났을 때 | `page`, `error`, `browser` |

- `request_id`는 화면에 보이는 오류 번호의 뒷부분이다. 웹 서버가 정해 `X-Request-ID`로 API에 넘긴다.
- `route`는 `/api/v1/events/:event_id`처럼 묶인 주소라 기능별로 모아 볼 때 쓴다.
- 1초 넘게 걸린 요청은 성공해도 Warn으로 남는다.
- `/health`와 안 읽은 알림 수 확인은 정상이면 남기지 않는다. 가장 자주 오는 요청이라 로그 비용만 늘린다.

GORM의 기본 로거는 쓰지 않는다. SQL에 값이 그대로 들어가 일정 제목 같은 개인정보가 남기 때문이다 (`internal/database/logger.go`).

오류 번호로 로그를 찾는 방법과 코드 목록은 [ERRORS.md](./ERRORS.md)에 있다.
