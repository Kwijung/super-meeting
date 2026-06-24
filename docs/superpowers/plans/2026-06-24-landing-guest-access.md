# 랜딩 + 게스트 참석 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 인증된 호스트가 추측불가 ID의 회의(meeting)를 만들고, 게스트가 계정 없이 그 링크 + 이름으로 참석할 수 있게 한다. 로그인 후 랜딩 페이지(회의 만들기 / 참가 / 내 기록)를 둔다.

**Architecture:** 새 `meetings` 엔티티(추측불가 id)를 도입하고 **id를 LiveKit room name으로 그대로 사용**해 Phase 2/3의 `{room}` API(채팅·녹화)를 재사용한다. 토큰은 기존 `token.Issuer.Issue(identity, room, ttl)`를 재사용하되 호스트/게스트 두 경로로 나누고, 게스트 경로는 meeting 존재만 확인하고 로그인 없이 발급한다. 프론트는 react-router로 로그인/랜딩/방 페이지를 분리하고 게스트 진입을 추가한다.

**Tech Stack:** Go 1.26 (control-plane: meeting 서비스 + API), pgx/v5 + sqlc + golang-migrate (meetings 테이블), 기존 `token.Issuer`(LiveKit JWT), TypeScript + React + **react-router-dom**(프론트 라우팅).

## Global Constraints

- Go 1.26. 모듈 경로 `github.com/iacloud/super-meeting/control-plane`.
- 기존 고정 의존성 유지(livekit/protocol v1.46.0, server-sdk-go/v2, chi/v5, pgx/v5, golang-migrate, google/uuid). 신규 프론트 의존성: `react-router-dom`.
- **meeting id = LiveKit room name** — Phase 2/3 `{room}` API(messages/recordings)와 `room_name` 컬럼은 그대로 meeting id를 받는다(변경 없음).
- meeting id는 추측불가 + 읽기 쉬운 형식 `xxx-xxxx-xxx`(소문자 영숫자, crypto/rand). 자유 텍스트 방 이름은 폐지.
- 토큰은 기존 `token.Issuer.Issue(identity, room string, ttl time.Duration)` 재사용. 만료 기본 1시간.
- `created_by`/`identity`/게스트 `name`은 클라이언트 제공(Phase 1/2의 약한 신뢰 경계 계승; SSO는 후속). 회의 생성은 호스트(로그인 identity 동반)만.
- `GET /api/meetings/{id}`와 guest-token은 **공개**(게스트 미인증 호출).
- 마이그레이션 번호: 현재 master는 `0001_chat`·`0002_recordings`. meetings는 **`0003_meetings`**.
- 커밋: Conventional Commits, 끝에 `Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>`.

## 기존 코드 컨텍스트 (master)

- `internal/token`: `func NewIssuer(apiKey, apiSecret string) *Issuer`, `func (i *Issuer) Issue(identity, room string, ttl time.Duration) (string, error)`.
- `internal/db`: `Connect`/`Migrate`(embed golang-migrate, pgx5 스킴)/`New(DBTX)`, sqlc `Queries`, 마이그레이션 `internal/db/migrations/` (0001_chat, 0002_recordings), `sqlc.yaml`(pgx/v5, uuid override, nullable→pgtype).
- `internal/api`: `NewRouter(a auth.Authenticator, rooms room.Service, iss *token.Issuer, logger *slog.Logger, chat chatService, rec recordingService, webhookAPIKey, webhookAPISecret string) http.Handler`. 핸들러는 chi, JSON 디코드 분리(malformed→400, 빈 필드→400), `errors.Is` 센티넬 매핑.
- `internal/auth`: `Authenticator{ Authenticate(username, password) (identity string, ok bool) }`, `NewStaticAuth(spec)`.
- `cmd/server/main.go`: config→migrate→pool→서비스→NewRouter 배선.
- `web/src`: `api.ts`(`API_BASE`= `import.meta.env.VITE_API_BASE ?? ""` 상대경로, `postJSON`/`requestJSON` 헬퍼; `login`, `getToken`, `LIVEKIT_URL`, chat/recording 메서드), `App.tsx`(token 상태로 JoinForm↔MeetingRoom 분기), `JoinForm.tsx`(room+username+password), `MeetingRoom.tsx`(props `token, room, identity, onLeave`), `ChatPanel.tsx`/`RecordingControls.tsx`(props room, identity). **라우터 없음.** `vite.config.ts`에 `/api`→`:8080` dev proxy.

---

### Task 1: meetings 마이그레이션 + sqlc 쿼리

**Files:**
- Create: `control-plane/internal/db/migrations/0003_meetings.up.sql`
- Create: `control-plane/internal/db/migrations/0003_meetings.down.sql`
- Modify: `control-plane/internal/db/queries.sql`
- Modify: (sqlc 재생성) `control-plane/internal/db/models.go`, `queries.sql.go`
- Test: `control-plane/internal/db/meetings_test.go`

**Interfaces:**
- Consumes: 기존 db 연결/마이그레이션, `newQueries(t)` 헬퍼(queries_test.go).
- Produces: sqlc `Queries` 메서드 `CreateMeeting(ctx, CreateMeetingParams{ID, CreatedBy, Title})`, `GetMeeting(ctx, id string)`, `ListMeetingsByHost(ctx, createdBy string)`. `Meeting` 모델: `ID, CreatedBy string`, `Title pgtype.Text`, `CreatedAt pgtype.Timestamptz`.

- [ ] **Step 1: 마이그레이션 SQL 작성**

`0003_meetings.up.sql`:

```sql
CREATE TABLE meetings (
    id         text PRIMARY KEY,
    created_by text NOT NULL,
    title      text,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_meetings_created_by ON meetings (created_by, created_at);
```

`0003_meetings.down.sql`:

```sql
DROP TABLE IF EXISTS meetings;
```

- [ ] **Step 2: 쿼리 SQL 추가**

`queries.sql`에 추가(기존 쿼리 유지):

```sql
-- name: CreateMeeting :one
INSERT INTO meetings (id, created_by, title)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetMeeting :one
SELECT * FROM meetings WHERE id = $1;

-- name: ListMeetingsByHost :many
SELECT * FROM meetings WHERE created_by = $1 ORDER BY created_at DESC;
```

- [ ] **Step 3: 생성 + 통합 테스트 작성(실패 확인)**

Run: `cd control-plane && sqlc generate` (또는 `go run github.com/sqlc-dev/sqlc/cmd/sqlc@latest generate`).

`meetings_test.go` (테스트 postgres on 5434; `newQueries`/`testURL` 재사용):

```go
package db

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestMeetingCRUD(t *testing.T) {
	q, done := newQueries(t)
	defer done()
	ctx := context.Background()

	m, err := q.CreateMeeting(ctx, CreateMeetingParams{
		ID: "abc-defg-hij", CreatedBy: "alice",
		Title: pgtype.Text{String: "주간회의", Valid: true},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if m.ID != "abc-defg-hij" || m.CreatedBy != "alice" || !m.Title.Valid {
		t.Fatalf("unexpected meeting: %+v", m)
	}

	got, err := q.GetMeeting(ctx, "abc-defg-hij")
	if err != nil || got.ID != m.ID {
		t.Fatalf("get: %+v err=%v", got, err)
	}

	list, err := q.ListMeetingsByHost(ctx, "alice")
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %d err=%v", len(list), err)
	}
}
```

Run: `cd control-plane && TEST_DATABASE_URL="postgres://meeting:meeting@localhost:5434/meeting?sslmode=disable" go test ./internal/db/ -run TestMeeting`
Expected: 처음엔 컴파일 실패(생성 전) → 생성 후 PASS. 생성 타입(`Title pgtype.Text`)에 맞춰 테스트 조정.

- [ ] **Step 4: 통과 확인**

Run: `cd control-plane && TEST_DATABASE_URL="postgres://meeting:meeting@localhost:5434/meeting?sslmode=disable" go test ./internal/db/`
Expected: PASS(기존 + meetings). `go build ./...` 성공.

- [ ] **Step 5: 커밋**

```bash
git add control-plane/internal/db/ control-plane/sqlc.yaml
git commit -m "feat: meetings 스키마와 sqlc 쿼리 추가"
```

---

### Task 2: `internal/meeting` 서비스 (id 생성 + create/get/list)

**Files:**
- Create: `control-plane/internal/meeting/id.go`
- Create: `control-plane/internal/meeting/meeting.go`
- Test: `control-plane/internal/meeting/id_test.go`
- Test: `control-plane/internal/meeting/meeting_test.go`

**Interfaces:**
- Consumes: db `Queries`(Task 1) — `CreateMeeting`, `GetMeeting`, `ListMeetingsByHost`.
- Produces:
  ```go
  func GenerateID() string  // "xxx-xxxx-xxx" lowercase [a-z0-9], crypto/rand
  type Meeting struct { ID, CreatedBy, Title string; CreatedAt time.Time }
  var ErrNotFound = errors.New("meeting not found")
  type Querier interface {
      CreateMeeting(ctx context.Context, arg db.CreateMeetingParams) (db.Meeting, error)
      GetMeeting(ctx context.Context, id string) (db.Meeting, error)
      ListMeetingsByHost(ctx context.Context, createdBy string) ([]db.Meeting, error)
  }
  func NewService(q Querier, genID func() string) *Service
  func (s *Service) Create(ctx context.Context, host, title string) (Meeting, error)
  func (s *Service) Get(ctx context.Context, id string) (Meeting, error)   // ErrNotFound on no rows
  func (s *Service) ListByHost(ctx context.Context, host string) ([]Meeting, error)
  ```
  `var _ Querier = (*db.Queries)(nil)` 컴파일 어설션.

- [ ] **Step 1: id 생성 실패 테스트 + 구현**

`id_test.go`:

```go
package meeting

import (
	"regexp"
	"testing"
)

func TestGenerateID_Format(t *testing.T) {
	re := regexp.MustCompile(`^[a-z0-9]{3}-[a-z0-9]{4}-[a-z0-9]{3}$`)
	seen := map[string]bool{}
	for i := 0; i < 200; i++ {
		id := GenerateID()
		if !re.MatchString(id) {
			t.Fatalf("bad id format: %q", id)
		}
		if seen[id] {
			t.Fatalf("collision within 200: %q", id)
		}
		seen[id] = true
	}
}
```

`id.go`:

```go
package meeting

import "crypto/rand"

const idAlphabet = "abcdefghijklmnopqrstuvwxyz0123456789"

// GenerateID returns an unguessable, human-readable room id like "abc-defg-hij".
func GenerateID() string {
	const layout = "xxx-xxxx-xxx"
	buf := make([]byte, len(layout))
	rnd := make([]byte, len(layout))
	if _, err := rand.Read(rnd); err != nil {
		panic("meeting: crypto/rand failed: " + err.Error())
	}
	for i, c := range layout {
		if c == '-' {
			buf[i] = '-'
			continue
		}
		buf[i] = idAlphabet[int(rnd[i])%len(idAlphabet)]
	}
	return string(buf)
}
```

Run: `cd control-plane && go test ./internal/meeting/ -run TestGenerateID`
Expected: PASS.

- [ ] **Step 2: 서비스 실패 테스트 작성**

`meeting_test.go` (fake Querier 인메모리):

```go
package meeting

import (
	"context"
	"testing"
)

func TestCreate_GeneratesIDAndStores(t *testing.T) {
	q := newFakeQuerier()
	s := NewService(q, func() string { return "fix-edid-001" })

	m, err := s.Create(context.Background(), "alice", "주간")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if m.ID != "fix-edid-001" || m.CreatedBy != "alice" || m.Title != "주간" {
		t.Fatalf("unexpected: %+v", m)
	}
	if _, ok := q.byID["fix-edid-001"]; !ok {
		t.Fatal("not stored")
	}
}

func TestGet_NotFound(t *testing.T) {
	s := NewService(newFakeQuerier(), GenerateID)
	if _, err := s.Get(context.Background(), "nope-xxxx-yyy"); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestListByHost(t *testing.T) {
	q := newFakeQuerier()
	s := NewService(q, func() string { return "aaa-bbbb-ccc" })
	s.Create(context.Background(), "alice", "")
	got, err := s.ListByHost(context.Background(), "alice")
	if err != nil || len(got) != 1 {
		t.Fatalf("list: %d err=%v", len(got), err)
	}
}
```

`newFakeQuerier`는 `Querier`를 만족하는 인메모리 fake(테스트 파일 내; `byID` 맵, GetMeeting은 없으면 `pgx.ErrNoRows` 반환).

- [ ] **Step 3: 테스트 실패 확인**

Run: `cd control-plane && go test ./internal/meeting/`
Expected: 컴파일 실패(`NewService`/`Service`/`ErrNotFound`/`Meeting` 미정의).

- [ ] **Step 4: meeting.go 구현**

`meeting.go`: `Querier` 인터페이스, `Meeting` DTO, `ErrNotFound`, `NewService`, `Create`(genID → `CreateMeeting` → DTO), `Get`(`GetMeeting` → `pgx.ErrNoRows`면 `ErrNotFound` → DTO), `ListByHost`(`ListMeetingsByHost` → DTO 슬라이스). `db.Meeting`→`Meeting` 변환(nullable `Title pgtype.Text`→string, `CreatedAt`→time.Time). `var _ Querier = (*db.Queries)(nil)`.

- [ ] **Step 5: 테스트 통과 확인 후 커밋**

Run: `cd control-plane && go test ./internal/meeting/ && go build ./...`
Expected: PASS, 빌드 성공.

```bash
git add control-plane/internal/meeting/
git commit -m "feat: meeting 서비스(id 생성 + 생성/조회/목록) 추가"
```

---

### Task 3: meetings API + 호스트/게스트 토큰 + main 배선

**Files:**
- Create: `control-plane/internal/api/meeting.go`
- Modify: `control-plane/internal/api/api.go` (NewRouter에 meeting 서비스 주입 + 라우트)
- Modify: `control-plane/internal/api/api_test.go` (newTestRouter 갱신)
- Modify: `control-plane/cmd/server/main.go` (meeting 서비스 배선)
- Test: `control-plane/internal/api/meeting_test.go`

**Interfaces:**
- Consumes: `meeting.Service`(메서드 부분집합 `meetingService` 인터페이스), 기존 `*token.Issuer`.
- Produces: `NewRouter`에 `meetings meetingService` 9번째 인자 추가(기존 8개 뒤). 라우트:
  - `POST /api/meetings` `{host, title}` → 201 `{id, createdBy, title, createdAt}`
  - `GET /api/meetings/{id}` → 200 meeting | 404
  - `GET /api/meetings?host=` → 200 배열
  - `POST /api/meetings/{id}/token` `{identity}` → 200 `{token}` | 404(meeting 없음)
  - `POST /api/meetings/{id}/guest-token` `{name}` → 200 `{token}` | 404 | 400(빈 이름)
  - `meetingService`: `Create(ctx, host, title)(meeting.Meeting,error)`, `Get(ctx,id)(meeting.Meeting,error)`, `ListByHost(ctx,host)([]meeting.Meeting,error)`. `*meeting.Service`가 만족(`var _ meetingService = (*meeting.Service)(nil)`).

- [ ] **Step 1: meetingService 인터페이스 + 실패 테스트**

`meeting.go`(api) 상단:

```go
type meetingService interface {
	Create(ctx context.Context, host, title string) (meeting.Meeting, error)
	Get(ctx context.Context, id string) (meeting.Meeting, error)
	ListByHost(ctx context.Context, host string) ([]meeting.Meeting, error)
}
```

`meeting_test.go`(api): fake meetingService로 라우트 상태코드 테스트:

```go
func TestCreateMeeting_201(t *testing.T) {
	rec := post(t, newTestRouter(), "/api/meetings", map[string]string{"host": "alice", "title": "주간"})
	if rec.Code != 201 {
		t.Fatalf("want 201, got %d: %s", rec.Code, rec.Body)
	}
}
func TestGuestToken_404_WhenMeetingMissing(t *testing.T) {
	rec := post(t, routerWithNoMeeting(), "/api/meetings/nope-xxxx-yyy/guest-token", map[string]string{"name": "bob"})
	if rec.Code != 404 {
		t.Fatalf("want 404, got %d", rec.Code)
	}
}
func TestGuestToken_200_WhenExists(t *testing.T) {
	rec := post(t, routerWithMeeting("abc-defg-hij"), "/api/meetings/abc-defg-hij/guest-token", map[string]string{"name": "bob"})
	if rec.Code != 200 {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body)
	}
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || got["token"] == "" {
		t.Fatalf("expected token, got %s err=%v", rec.Body, err)
	}
}
func TestGuestToken_400_EmptyName(t *testing.T) {
	rec := post(t, routerWithMeeting("abc-defg-hij"), "/api/meetings/abc-defg-hij/guest-token", map[string]string{"name": ""})
	if rec.Code != 400 {
		t.Fatalf("want 400, got %d", rec.Code)
	}
}
```

(`routerWithMeeting`/`routerWithNoMeeting`는 fake meetingService를 다르게 구성한 `NewRouter` 헬퍼 — meeting Get이 존재/ErrNotFound 반환. `post` httptest 헬퍼는 기존 api_test.go 재사용. token issuer는 테스트용 더미 key/secret.)

- [ ] **Step 2: newTestRouter 갱신 + 실패 확인**

`api_test.go`의 `newTestRouter()`(및 chat/recording 테스트 라우터 헬퍼)를 9번째 인자(`&fakeMeeting{}`)로 갱신.

Run: `cd control-plane && go test ./internal/api/`
Expected: 컴파일 실패(NewRouter arity, 라우트 없음).

- [ ] **Step 3: 핸들러 + 라우트 + 토큰 구현**

`meeting.go`(api) 핸들러:
- `createMeetingHandler(svc)`: 디코드(malformed→400) → `host` 빈값→400 → `svc.Create(host, title)` → 201 메시지.
- `getMeetingHandler(svc)`: `svc.Get(id)` → `errors.Is(err, meeting.ErrNotFound)`→404 → 200 메타.
- `listMeetingsHandler(svc)`: query `host` → `svc.ListByHost` → 200.
- `meetingTokenHandler(svc, iss)`: 디코드 → `identity` 빈값→400 → `svc.Get(id)`(없으면 404) → `iss.Issue(identity, id, time.Hour)` → 200 `{token}`.
- `guestTokenHandler(svc, iss)`: 디코드 → `name` 빈값→400 → `svc.Get(id)`(없으면 404) → `iss.Issue(name, id, time.Hour)` → 200 `{token}`.

`api.go`의 `NewRouter`에 `meetings meetingService` 추가 + 라우트 등록. `var _ meetingService = (*meeting.Service)(nil)` 어설션. import `internal/meeting`, `time`.

- [ ] **Step 4: 테스트 통과 확인**

Run: `cd control-plane && go test ./internal/api/`
Expected: PASS(기존 + meeting).

- [ ] **Step 5: main 배선 + 빌드 확인**

`main.go`: `meetingSvc := meeting.NewService(dbpkg.New(pool), meeting.GenerateID)` 생성 후 `api.NewRouter(..., meetingSvc)`에 전달(9번째 인자). (기존 NewRouter 호출부 갱신.)

Run: `cd control-plane && go build ./... && go vet ./...`
Expected: 성공.

- [ ] **Step 6: 커밋**

```bash
git add control-plane/internal/api/ control-plane/cmd/server/main.go
git commit -m "feat: meetings API와 호스트/게스트 토큰 + 배선 추가"
```

---

### Task 4: 프론트 라우팅 도입 + 로그인 페이지 분리 + api 메서드

**Files:**
- Modify: `web/package.json` (react-router-dom 추가)
- Modify: `web/src/api.ts` (meeting 메서드 추가)
- Create: `web/src/LoginPage.tsx`
- Modify: `web/src/App.tsx` (BrowserRouter + 라우트)
- Test: `web/src/api.test.ts` (meeting 메서드 테스트 추가)

**Interfaces:**
- Consumes: 제어평면 meetings API(Task 3).
- Produces: `api.ts` 추가 — `createMeeting(host, title?)`, `getMeeting(id)`, `listMeetings(host)`, `meetingToken(id, identity)`, `guestToken(id, name)`. 라우트: `/login`, `/` (랜딩 — Task 5), `/room/:id` (Task 6). 인증 상태는 로그인 시 받은 identity를 `localStorage`(키 `sm.identity`)에 저장.

- [ ] **Step 1: react-router 추가 + api 메서드 + 실패 테스트**

Run: `cd web && npm install react-router-dom`

`api.test.ts`에 추가(fetch mock):

```ts
describe("meetings", () => {
  it("createMeeting returns meeting", async () => {
    vi.stubGlobal("fetch", vi.fn(async () =>
      new Response(JSON.stringify({ id: "abc-defg-hij", createdBy: "alice", title: "주간" }), { status: 201 })));
    await expect(createMeeting("alice", "주간")).resolves.toMatchObject({ id: "abc-defg-hij" });
  });
  it("guestToken returns token", async () => {
    vi.stubGlobal("fetch", vi.fn(async () =>
      new Response(JSON.stringify({ token: "jwt-xyz" }), { status: 200 })));
    await expect(guestToken("abc-defg-hij", "bob")).resolves.toBe("jwt-xyz");
  });
  it("getMeeting throws on 404", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => new Response("{}", { status: 404 })));
    await expect(getMeeting("nope")).rejects.toThrow();
  });
});
```

- [ ] **Step 2: 테스트 실패 확인**

Run: `cd web && npm test`
Expected: FAIL(meeting 메서드 미정의).

- [ ] **Step 3: api.ts meeting 메서드 구현**

`api.ts`에 추가(상대경로, 기존 헬퍼 재사용; `getMeeting`은 GET):

```ts
export type Meeting = { id: string; createdBy: string; title?: string; createdAt?: string };
export async function createMeeting(host: string, title?: string): Promise<Meeting> {
  return postJSON("/api/meetings", { host, title: title ?? "" });
}
export async function getMeeting(id: string): Promise<Meeting> {
  return requestJSON(`/api/meetings/${encodeURIComponent(id)}`, "GET");
}
export async function listMeetings(host: string): Promise<Meeting[]> {
  return requestJSON(`/api/meetings?host=${encodeURIComponent(host)}`, "GET");
}
export async function meetingToken(id: string, identity: string): Promise<string> {
  const d = await postJSON(`/api/meetings/${encodeURIComponent(id)}/token`, { identity });
  return d.token;
}
export async function guestToken(id: string, name: string): Promise<string> {
  const d = await postJSON(`/api/meetings/${encodeURIComponent(id)}/guest-token`, { name });
  return d.token;
}
```

(`requestJSON`의 GET 시그니처는 기존 구현에 맞춤 — 없으면 GET용 헬퍼 추가.)

- [ ] **Step 4: LoginPage + App 라우팅**

`LoginPage.tsx`: username/password 입력 → `login()` → 성공 시 `localStorage.setItem("sm.identity", identity)` + `navigate("/")`. 실패 시 에러 표시.

`App.tsx`: `BrowserRouter`로 재구성 —
```tsx
<BrowserRouter>
  <Routes>
    <Route path="/login" element={<LoginPage />} />
    <Route path="/" element={<RequireAuth><LandingPage /></RequireAuth>} />
    <Route path="/room/:id" element={<RoomPage />} />
    <Route path="*" element={<Navigate to="/" replace />} />
  </Routes>
</BrowserRouter>
```
`RequireAuth`: `localStorage.getItem("sm.identity")` 없으면 `/login`로 리다이렉트. `LandingPage`(Task 5)/`RoomPage`(Task 6)는 이 task에서 최소 스텁으로 두고 다음 task에서 채운다(스텁이라도 라우팅·로그인 흐름은 이 task에서 검증).

- [ ] **Step 5: 테스트/빌드 통과 + 커밋**

Run: `cd web && npm test && npm run build`
Expected: api 테스트 PASS, 타입체크/빌드 성공(스텁 페이지 포함).

```bash
git add web/package.json web/package-lock.json web/src/
git commit -m "feat: 프론트 라우팅 도입 + 로그인 페이지 + meeting api 메서드"
```

---

### Task 5: 랜딩 페이지 (회의 만들기 / 참가 / 내 기록)

**Files:**
- Create: `web/src/LandingPage.tsx`
- Modify: `web/src/App.tsx` (스텁 → 실제 LandingPage import)

**Interfaces:**
- Consumes: `api.ts`(`createMeeting`, `listMeetings`, 기존 `listRecordings`), react-router `useNavigate`, `localStorage` identity.
- Produces: 인증 사용자용 랜딩. **[회의 만들기]** → `createMeeting(identity, title)` → `/room/{id}` 이동 + 링크 복사. **[참가]** → id/링크 입력 → `/room/{id}`. **[내 기록]** → `listMeetings(identity)` 목록(각 회의 링크 + 기존 recordings 조회 진입).

- [ ] **Step 1: LandingPage 구현**

`LandingPage.tsx`: identity = `localStorage.getItem("sm.identity")`.
- 회의 만들기: 제목 입력(옵션) + 버튼 → `createMeeting(identity, title)` → `navigate(\`/room/${m.id}\`)`. 생성 직후 공유 링크(`${location.origin}/room/${m.id}`)를 클립보드 복사 + 표시.
- 참가: 입력창에 id 또는 전체 링크 붙여넣기 → id 파싱(`/room/{id}` 또는 raw id) → `navigate(\`/room/${id}\`)`.
- 내 기록: 마운트 시 `listMeetings(identity)` → 목록(제목/id/생성일 + "열기" 링크). (회의별 녹화 다시보기는 RoomPage 또는 기록 상세에서 기존 `listRecordings(id)` 재사용 — 최소: 회의 목록 + 링크.)
- 로그아웃: `localStorage.removeItem("sm.identity")` + `/login`.

> 화면 없음/에러: `listMeetings` 실패는 콘솔 로깅 + "회의 없음" 표시. 인라인 스타일(기존 관례) 또는 기존 CSS.

- [ ] **Step 2: 빌드 + 테스트**

Run: `cd web && npm run build && npm test`
Expected: 타입체크/빌드 성공, 기존 테스트 PASS.

- [ ] **Step 3: 커밋**

```bash
git add web/src/LandingPage.tsx web/src/App.tsx
git commit -m "feat: 랜딩 페이지(회의 만들기/참가/내 기록)"
```

---

### Task 6: `/room/:id` 페이지 + 게스트 진입

**Files:**
- Create: `web/src/RoomPage.tsx`
- Modify: `web/src/App.tsx` (스텁 → 실제 RoomPage)
- Modify: `web/src/MeetingRoom.tsx` (필요 시 props 정리 — room=id, identity)

**Interfaces:**
- Consumes: `api.ts`(`getMeeting`, `meetingToken`, `guestToken`, `LIVEKIT_URL`), `useParams`(id), `localStorage` identity, 기존 `MeetingRoom`.
- Produces: `/room/:id` 페이지 — 인증 사용자면 `meetingToken(id, identity)`로 입장; 미인증(게스트)면 이름 입력 → `guestToken(id, name)`로 입장. 없는 id → "회의를 찾을 수 없습니다".

- [ ] **Step 1: RoomPage 구현**

`RoomPage.tsx`: `const { id } = useParams()`.
- 마운트 시 `getMeeting(id)`로 존재 확인 → 404면 "회의를 찾을 수 없습니다" 표시(랜딩 링크).
- 인증 identity(`localStorage`)가 있으면: `meetingToken(id, identity)` → `MeetingRoom`(token, room=id, identity).
- identity 없으면(게스트): **이름 입력 폼** → 제출 시 `guestToken(id, name)` → `MeetingRoom`(token, room=id, identity=name).
- `MeetingRoom`의 `onLeave` → 인증 사용자는 `/`(랜딩), 게스트는 종료 화면/이름 폼.

> `MeetingRoom`/`ChatPanel`/`RecordingControls`는 room=id, identity로 그대로 동작(meeting id = LiveKit room name). 기존 `App.tsx`의 token-기반 진입 로직은 라우팅으로 대체됐으니 잔여 사용처 정리.

- [ ] **Step 2: 빌드 + 테스트**

Run: `cd web && npm run build && npm test`
Expected: 성공.

- [ ] **Step 3: 커밋**

```bash
git add web/src/RoomPage.tsx web/src/App.tsx web/src/MeetingRoom.tsx
git commit -m "feat: /room/:id 페이지 + 게스트 이름 입장"
```

---

### Task 7: 기존 자유-이름 token 경로 정리

**Files:**
- Modify: `control-plane/internal/api/api.go` (구 `POST /api/rooms/{room}/token` 제거)
- Modify: `control-plane/internal/api/api_test.go` (해당 테스트 제거/대체)
- Modify: `web/src/api.ts` (구 `getToken` 제거), `web/src/JoinForm.tsx` (미사용이면 제거)

**Interfaces:**
- Consumes: Task 3의 meeting 토큰 경로가 대체.
- Produces: 자유-이름 token 경로 제거. 룸 생성/토큰은 meeting 경로로 일원화. (Phase 1 `POST /api/rooms`(room.Service.Create)는 LiveKit 룸 생성에 여전히 쓰일 수 있으니 제거 전 사용처 확인 — meeting 생성 시 LiveKit 룸이 join 시 auto-create되면 불필요. 사용처 없으면 제거, 있으면 유지.)

- [ ] **Step 1: 구 token 경로/테스트 제거**

`api.go`에서 구 `r.Post("/api/rooms/{room}/token", tokenHandler(iss))` 라우트와 `tokenHandler`(미사용 시) 제거. `api_test.go`의 `TestIssueToken_*`(구 경로) 제거 또는 meeting 토큰 테스트로 대체. `JoinForm.tsx`/구 `getToken`이 더는 import되지 않으면 제거.

> 주의: Phase 1 `room.Service`/`POST /api/rooms`(LiveKit CreateRoom)와 webhook은 건드리지 않는다. 오직 자유-이름 **token 발급** 경로만 제거. 제거 후 `grep`으로 잔여 참조가 없는지 확인.

- [ ] **Step 2: 빌드 + 테스트(양쪽)**

Run: `cd control-plane && go build ./... && go test ./internal/api/`
Run: `cd web && npm test && npm run build`
Expected: 모두 PASS(제거된 경로 참조 없음).

- [ ] **Step 3: 커밋**

```bash
git add control-plane/internal/api/ web/src/
git commit -m "refactor: 자유-이름 토큰 경로 제거(meeting 경로로 일원화)"
```

---

### Task 8: E2E 통합 검증

**Files:**
- Create: `docs/superpowers/verification/2026-06-24-landing-guest-e2e.md`

**Interfaces:**
- Consumes: 전체 스택 + 제어평면 + 프론트.
- Produces: 재현 가능한 검증 절차 + 실제 결과.

- [ ] **Step 1: 전체 스택 기동**

docker 스택(livekit/redis/postgres 5434/minio/egress) 확인/기동. 제어평면 기동(`.env` + `AUTH_USERS="alice:wonderland,bob:builder"`), 프론트 dev(`npm run dev`).

- [ ] **Step 2: meetings API 스모크 (실제 출력 캡처)**

```bash
B=localhost:8080
# 회의 생성(호스트 alice)
curl -fsS -XPOST $B/api/meetings -H 'content-type: application/json' -d '{"host":"alice","title":"데모"}'   # → {id,...}
# 존재 확인(공개)
curl -fsS $B/api/meetings/<id>                                                                                # → 200 meta
# 없는 id
curl -sS -o /dev/null -w '%{http_code}\n' $B/api/meetings/no-such-xx                                          # → 404
# 호스트 토큰
curl -fsS -XPOST $B/api/meetings/<id>/token -H 'content-type: application/json' -d '{"identity":"alice"}'     # → {token}
# 게스트 토큰(login 없이)
curl -fsS -XPOST $B/api/meetings/<id>/guest-token -H 'content-type: application/json' -d '{"name":"게스트김"}'  # → {token}
# 없는 회의 게스트 토큰
curl -sS -o /dev/null -w '%{http_code}\n' -XPOST $B/api/meetings/no-such-xx/guest-token -H 'content-type: application/json' -d '{"name":"x"}'  # → 404
# 빈 이름
curl -sS -o /dev/null -w '%{http_code}\n' -XPOST $B/api/meetings/<id>/guest-token -H 'content-type: application/json' -d '{"name":""}'         # → 400
# 내 회의 목록
curl -fsS "$B/api/meetings?host=alice"                                                                        # → [meeting]
```
DB 확인: `docker compose exec -T postgres psql -U meeting -c "select id, created_by, title from meetings;"`.

- [ ] **Step 3: 브라우저 흐름 (수동 절차 문서화)**

호스트: `/login`(alice/wonderland) → 랜딩 → 회의 만들기 → `/room/{id}` + 링크 복사. 게스트: 다른 브라우저(미로그인)에서 그 링크 → 이름 입력 → 입장 → 호스트·게스트가 서로 보임. 자동화 불가 부분은 수동 절차 + 기대 결과로 문서화.

- [ ] **Step 4: 프론트 빌드/테스트 + 문서화 + 커밋**

Run: `cd web && npm test && npm run build` (통과).
`docs/superpowers/verification/2026-06-24-landing-guest-e2e.md`에 절차·실제 출력·통과/수동을 정직히 기록. 시작 프로세스 정리, compose 스택 유지.

```bash
git add docs/superpowers/verification/
git commit -m "docs: 랜딩+게스트 E2E 검증 절차와 결과 기록"
```

---

## 완료 기준

- 호스트가 로그인 → 랜딩에서 회의를 만들면 추측불가 id의 방과 공유 링크가 생긴다.
- 게스트가 그 링크를 열고 이름만 입력하면 계정 없이 회의에 입장한다.
- 없는 회의 링크는 404로 처리된다.
- meeting id가 곧 LiveKit room name이라 채팅/녹화가 그대로 동작한다.
- 자유-이름 토큰 경로는 제거되고 meeting 경로로 일원화된다.
- 모든 Go 단위/통합 테스트와 프론트 단위 테스트가 통과한다.

## 범위 밖 (후속)

- 회원가입/SSO, 호스트 전용 권한, 대기실/비밀번호, 회의 예약·캘린더
- Phase 4 실시간 자막(별도 스펙; transcripts 마이그레이션은 0004로)
