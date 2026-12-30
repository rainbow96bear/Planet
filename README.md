# 🪐 Planet

**친구의 시간과 내 시간을 한곳에서 보는 캘린더 기반 소셜 플랫폼**

Planet은 일정을 기록하고, 원하는 일정을 다른 사람과 공유하는 서비스입니다.
일정 관리 앱처럼 내 하루를 정리하면서, 관심 있는 사람의 일정을 내 캘린더에 겹쳐 볼 수 있습니다.

> **Planet = Plan + Network**
> People → Time → Relationship — "함께 보낸 시간"을 관계의 기준으로 삼습니다.

> 🚧 **개발 중입니다.** 아직 공개 배포 전이며, 지인 대상 공개를 목표로 만들고 있습니다.

---

## 왜 만들었나

약속을 잡으려면 서로의 일정을 하나씩 물어봐야 합니다. 일정 앱은 나만 보고, SNS는 이미 지나간 일을 보여줍니다.

Planet은 그 사이에 있습니다. 지나간 순간이 아니라 **앞으로의 시간**을 공유해, 자연스럽게 함께할 기회를 만드는 것이 목표입니다.

## 핵심 개념

| 용어 | 뜻 | 비슷한 개념 |
|---|---|---|
| **Orbit** | 내가 관심 있는 사람의 시간을 내 캘린더로 끌어오는 것 | 팔로잉 |
| **Gravity** | 다른 사람을 끌어당기는 힘 | 팔로워 |

이름만 바꾼 것이 아니라 DB 모델, API, 화면까지 같은 용어를 사용합니다.

---

## 주요 기능

**캘린더**
- 일정 등록 · 수정 · 삭제 · 완료 표시, 종일 일정
- 일정별 공개 범위: 나만 보기 / Orbit 공개(내가 수락한 사람) / 전체 공개
- 월간 보기와 하루 보기
- 내 일정과 Orbit 일정을 레이어로 나눠 켜고 끄기

**소셜**
- 사용자 검색, Orbit 요청 · 수락 · 내보내기
- Orbit 승인 받기 설정: 끄면 누구나 바로 Orbit
- Orbit한 사람의 활동 피드와 탐색 피드
- 좋아요 · 응원 반응, 알림

**계정**
- 카카오 · 네이버 로그인
- 프로필 이미지와 닉네임 수정

---

## 기술 스택

| 영역 | 기술 |
|---|---|
| Backend | Go, Gin, GORM, PostgreSQL |
| Frontend | SvelteKit (Svelte 5 runes), TypeScript |
| 인증 | OAuth 2.0 (카카오 · 네이버), JWT |
| 테스트 · CI | Go test, Vitest, svelte-check, ESLint, GitHub Actions |
| 배포 (예정) | Cloud Run, Cloudflare, Supabase |

## 아키텍처

```mermaid
flowchart LR
    B[브라우저] -->|httpOnly 쿠키| W[SvelteKit 서버]
    W -->|Bearer 토큰| A[Go API]
    A --> D[(PostgreSQL)]
    A -->|인가 코드 확인| O[카카오 · 네이버]
```

- **토큰을 브라우저에 노출하지 않습니다.** JWT는 httpOnly 쿠키에 두고, SvelteKit 서버가 Go API 호출에 붙입니다.
- **Go API는 Handler → Service → Repository** 계층으로 나뉩니다.
- **볼 수 없는 일정은 SQL 조건에서 제외합니다.** 공개 범위 규칙을 한 함수에 모아 캘린더, 피드, 반응에 똑같이 적용합니다.
- **일정은 Soft Delete, 피드와 반응은 Hard Delete**로 처리하고, 연쇄 삭제는 하나의 트랜잭션으로 묶습니다.

### 폴더 구조

```
Planet/
├── api/                  # Go API 서버
│   ├── cmd/server/       # 진입점
│   └── internal/
│       ├── handler/      # HTTP 요청 · 응답
│       ├── service/      # 비즈니스 로직
│       ├── repository/   # DB 접근
│       ├── model/        # GORM 모델
│       ├── oauth/        # 카카오 · 네이버 검증
│       └── storage/      # 이미지 검사 · 저장
├── web/                  # SvelteKit 웹
│   └── src/
│       ├── lib/          # 컴포넌트, API 호출, 유틸
│       └── routes/       # 페이지와 서버 라우트
├── docker/               # 로컬 PostgreSQL
└── docs/                 # 개발 문서
```

---

## 시작하기

**필요한 것:** Go 1.24.3 이상, Node.js 20.19 이상(20.x) 또는 22.12 이상, Docker

### 1. 환경변수

예시 파일을 복사합니다.

```bash
cp api/.env.example api/.env
cp web/.env.example web/.env
```

아래 명령을 세 번 실행해 나온 값을 `api/.env`의 `ACCESS_TOKEN_SECRET`, `REFRESH_TOKEN_SECRET`, `TEMP_TOKEN_SECRET`에 하나씩 넣습니다.

```bash
node -e "console.log(require('crypto').randomBytes(32).toString('hex'))"
```

`web/.env`의 `ACCESS_TOKEN_SECRET`에는 **`api/.env`와 같은 값**을 넣습니다.

로그인까지 확인하려면 카카오 · 네이버 개발자 콘솔에서 발급한 키를 넣고, 예시 파일에 있는 Redirect URI를 콘솔에도 등록합니다.

> ⚠️ 실제 키는 `.env`에만 적습니다. `.env`는 Git에 올라가지 않지만 `.env.example`은 공개됩니다.

### 2. 데이터베이스

```bash
docker compose -f docker/docker-compose.yml up -d
```

### 3. API 서버

```bash
cd api
go run ./cmd/server
```

테이블은 서버를 처음 실행할 때 자동으로 만들어집니다.

### 4. 웹

새 터미널에서 실행한 뒤 <http://localhost:5173>을 엽니다.

```bash
cd web
npm ci
npm run dev
```

### 테스트

```bash
cd api && go vet ./... && go test ./...
```

```bash
cd web && npm run check && npm run lint && npm test
```

---

## 로드맵

### 1단계 · 기반 정리
- [x] 로컬 실행 방법과 환경변수 예시 정리
- [x] CI 정리: 대상 브랜치 수정, 키 유출 자동 검사
- [x] 공개 범위 3단계: 나만 보기 / Orbit 공개 / 전체 공개, 기본값은 나만 보기
- [x] Orbit 요청과 승인
- [ ] 일정 용어를 `events`로 통일하고 URL 정리 (`/@username`, `/events/[id]`)
- [ ] 세션 관리 강화, 회원 탈퇴

### 2단계 · 모바일 중심 화면
- [ ] 오늘의 내 일정과 Orbit 일정을 보여주는 새 홈
- [ ] 하단 메뉴, 로그인 전 소개 화면
- [ ] 휴대폰에 맞춘 캘린더와 일정 등록 화면
- [ ] PWA: 홈 화면 설치, 전체 화면 실행

### 3단계 · 계속 쓰게 되는 기능
- [ ] 일정 시작 전 푸시 알림, 알림 종류별 설정
- [ ] 반복 일정
- [ ] 다른 사람의 일정을 내 일정에 추가
- [ ] 일정 상세 페이지와 공유 링크

### 4단계 · 공개 준비
- [ ] 사용자 차단 · 신고
- [ ] 이미지 저장소 분리
- [ ] 배포, 오류 알림, DB 백업
- [ ] **지인 대상 공개**

### 이후 · 사용자 반응을 보고 결정
- 함께 비는 시간 찾기
- 공연 · 행사 일정과 일정 추천
- 일정 댓글, 1:1 대화

---

## 기술적으로 해결한 문제

<details>
<summary><b>일정이 9시간 밀리는 문제</b></summary>

- **원인:** 한국 시각에 UTC 표시인 `Z`를 그대로 붙여 저장했고, 화면은 이를 다시 로컬 시간으로 변환했습니다. 09:00 일정이 18:00으로 보이고, 수정할 때마다 더 밀렸습니다.
- **해결:** 로컬 시각을 UTC로 변환해 저장하고, 월별 조회 경계도 한국 시간으로 맞췄습니다. 저장만 고치면 매월 1일 새벽 일정이 지난달로 조회되기 때문입니다.
- **재발 방지:** CI는 UTC로 실행되어 이 버그를 놓칠 수 있어, 테스트 시간대를 한국으로 고정했습니다.
</details>

<details>
<summary><b>OAuth 로그인에서 사용자 ID를 그대로 믿던 구조</b></summary>

- **원인:** 웹 서버가 전달한 사용자 ID를 Go API가 검증 없이 사용했습니다. API를 직접 호출하면 다른 사람으로 로그인할 수 있는 구조였습니다.
- **해결:** Go API가 일회용 인가 코드를 카카오 · 네이버에 직접 확인하고, 제공자가 답한 ID만 사용합니다. 로그인을 시작한 브라우저인지 확인하는 `state` 검증도 추가했습니다.
</details>

<details>
<summary><b>비로그인 요청 하나로 서버가 종료되는 문제</b></summary>

- **원인:** 탐색 피드 핸들러가 비로그인일 때 자기 자신을 다시 호출해 무한 재귀에 빠졌습니다. Go의 스택 오버플로는 `recover`로 복구할 수 없어 프로세스 전체가 종료됐습니다.
- **해결:** 재귀를 없애고, 비로그인 사용자도 처리할 수 있도록 쿼리를 수정했습니다.
</details>

<details>
<summary><b>피드 조회의 N+1 쿼리</b></summary>

- **원인:** 좋아요 · 응원 수를 피드 항목마다 따로 조회했습니다.
- **해결:** PostgreSQL의 `FILTER`와 `BOOL_OR` 집계로 합쳐, 피드 개수와 관계없이 한 번의 쿼리로 조회합니다.
</details>

<details>
<summary><b>일정 삭제 중 비공개 데이터가 남는 문제</b></summary>

- **원인:** 일정, 피드, 반응을 따로 삭제해 중간에 실패하면 일정은 지워지고 피드만 남았습니다.
- **해결:** 삭제 전체를 하나의 트랜잭션으로 묶었습니다.
</details>

---

## 개발 방식

- `feature/*`, `fix/*` 브랜치에서 작업하고 `dev`에 합친 뒤 배포 브랜치로 보냅니다.
- PR마다 GitHub Actions가 빌드, 정적 검사, 테스트를 실행합니다.
- 작게 만들고 직접 써 보면서 고칩니다. 필요해지기 전에는 복잡한 구조를 추가하지 않습니다.

기획부터 백엔드, 프론트엔드, 인프라까지 혼자 만들고 있는 프로젝트입니다.

## 문서

- [로깅 가이드](./docs/LOGGING.md)
— 기획과 브랜드 문서