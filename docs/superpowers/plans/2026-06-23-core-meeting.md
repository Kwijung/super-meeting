# 코어 회의(1단계) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 자체 클라우드 K8s에 LiveKit(SFU)을 배포하고, Go 제어 평면이 인증·룸 관리·JWT 토큰 발급을 담당하며, React 프론트가 토큰으로 LiveKit에 연결해 50명 영상/음성 회의가 동작하는 최소 제품을 만든다.

**Architecture:** 미디어는 100% LiveKit이 처리하고(WebRTC), 우리 코드는 미디어 경로 밖이다. Go 제어 평면은 LiveKit Server SDK로 룸을 관리하고 참가자별 액세스 토큰을 발급하며 webhook을 수신한다. React 프론트는 제어 평면에서 토큰을 받아 LiveKit Client SDK로 룸에 연결한다. 1단계는 영속 저장소(PostgreSQL) 없이 LiveKit이 보유한 룸 상태에 의존하고, 인증은 설정 기반 정적 사용자로 단순하게 시작하되 provider를 인터페이스로 추상화해 향후 SSO 교체에 대비한다.

**Tech Stack:** LiveKit (SFU, self-hosted), Go 1.26+ (제어 평면, chi 라우터, livekit server-sdk-go/v2 + protocol/auth), TypeScript + React + Vite + @livekit/components-react (프론트), Docker Compose(로컬 개발), Kubernetes + Helm(배포), Redis(LiveKit 분산 상태).

## Global Constraints

- Go: 1.26 이상 (livekit/protocol v1.48.0 이 go>=1.26 을 요구). 모듈 경로 `github.com/iacloud/super-meeting/control-plane` (조직 git 호스트에 맞게 조정).
- LiveKit Server SDK: `github.com/livekit/server-sdk-go/v2`, 토큰은 `github.com/livekit/protocol/auth`. 구현 시작 시 `go get` 으로 최신 v2 마이너 버전을 고정하고 버전을 README에 기록한다.
- 프론트: Node 20+, `livekit-client` + `@livekit/components-react` + `@livekit/components-styles` 동일 메이저 버전으로 맞춘다.
- 룸 데이터 모델에는 처음부터 룸 타입 필드 `type: "interactive" | "broadcast"` 를 포함한다(특강형 확장 대비; 1단계에서는 항상 `interactive`).
- 미디어 전송은 WebRTC(DTLS-SRTP), 시그널링은 WSS. 토큰은 최소 권한·짧은 만료(기본 1시간).
- 비밀값(LiveKit API key/secret)은 코드/이미지에 하드코딩하지 않고 환경변수(로컬은 `.env`, K8s는 Secret)로 주입한다.
- 모노레포 구조: `deploy/`(인프라), `control-plane/`(Go), `web/`(프론트).
- 커밋 메시지는 Conventional Commits(`feat:`, `test:`, `chore:`, `docs:`)를 따른다.

---

### Task 1: 모노레포 구조 + 로컬 개발 인프라(LiveKit + Redis)

로컬에서 LiveKit과 Redis를 띄워 이후 모든 작업의 통합 기반을 만든다.

**Files:**
- Create: `deploy/dev/docker-compose.yaml`
- Create: `deploy/dev/livekit.yaml` (LiveKit 서버 설정)
- Create: `deploy/dev/.env.example`
- Create: `.gitignore`
- Create: `README.md`

**Interfaces:**
- Consumes: (없음 — 첫 작업)
- Produces: 로컬 LiveKit 서버가 `ws://localhost:7880` 에서 동작. 개발용 API key/secret 쌍(`devkey` / `devsecret-at-least-32-chars-long-xxxxx`)을 `.env.example` 로 노출. Redis는 `localhost:6379`.

- [ ] **Step 1: `.gitignore` 작성**

```
# Go
control-plane/bin/
*.test
# Node
web/node_modules/
web/dist/
# Env / secrets
.env
deploy/dev/.env
# OS
.DS_Store
```

- [ ] **Step 2: LiveKit 개발 설정 작성**

`deploy/dev/livekit.yaml`:

```yaml
port: 7880
rtc:
  tcp_port: 7881
  port_range_start: 50000
  port_range_end: 50100
  use_external_ip: false
redis:
  address: redis:6379
keys:
  devkey: devsecret-at-least-32-chars-long-xxxxx
webhook:
  api_key: devkey
  urls:
    - http://host.docker.internal:8080/webhook/livekit
logging:
  level: info
```

- [ ] **Step 3: docker-compose 작성**

`deploy/dev/docker-compose.yaml`:

```yaml
services:
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
  livekit:
    image: livekit/livekit-server:latest
    command: --config /etc/livekit.yaml
    depends_on:
      - redis
    ports:
      - "7880:7880"
      - "7881:7881"
      - "50000-50100:50000-50100/udp"
    volumes:
      - ./livekit.yaml:/etc/livekit.yaml
    extra_hosts:
      - "host.docker.internal:host-gateway"
```

`deploy/dev/.env.example`:

```
LIVEKIT_URL=ws://localhost:7880
LIVEKIT_API_KEY=devkey
LIVEKIT_API_SECRET=devsecret-at-least-32-chars-long-xxxxx
```

- [ ] **Step 4: 인프라 기동 검증**

Run: `cd deploy/dev && cp .env.example .env && docker compose up -d && sleep 5 && curl -fsS http://localhost:7880/ && echo OK`
Expected: LiveKit이 응답하고 `OK` 출력(루트 경로는 200 또는 LiveKit 안내 응답). 컨테이너 두 개가 `docker compose ps` 에서 `running`.

- [ ] **Step 5: README 작성 후 커밋**

`README.md` 에 모노레포 구조와 `docker compose up` 로컬 기동법을 적는다.

```bash
git add .gitignore README.md deploy/dev/
git commit -m "chore: 모노레포 구조와 로컬 LiveKit+Redis 개발 인프라 추가"
```

---

### Task 2: Go 제어 평면 스캐폴드 + 설정 로딩

제어 평면 모듈을 만들고 환경변수에서 설정을 읽는다.

**Files:**
- Create: `control-plane/go.mod`
- Create: `control-plane/internal/config/config.go`
- Test: `control-plane/internal/config/config_test.go`

**Interfaces:**
- Consumes: `.env` 의 `LIVEKIT_URL`, `LIVEKIT_API_KEY`, `LIVEKIT_API_SECRET`.
- Produces: `config.Config` 구조체 `{ LiveKitURL, LiveKitAPIKey, LiveKitAPISecret, HTTPAddr string }` 와 `config.Load() (*Config, error)`. 필수 값 누락 시 에러.

- [ ] **Step 1: 모듈 초기화**

Run: `cd control-plane && go mod init github.com/iacloud/super-meeting/control-plane`
Expected: `go.mod` 생성.

- [ ] **Step 2: 실패하는 테스트 작성**

`control-plane/internal/config/config_test.go`:

```go
package config

import "testing"

func TestLoad_ReadsEnv(t *testing.T) {
	t.Setenv("LIVEKIT_URL", "ws://localhost:7880")
	t.Setenv("LIVEKIT_API_KEY", "devkey")
	t.Setenv("LIVEKIT_API_SECRET", "secret-32-chars-xxxxxxxxxxxxxxxxx")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.LiveKitAPIKey != "devkey" {
		t.Errorf("got %q, want devkey", cfg.LiveKitAPIKey)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Errorf("default HTTPAddr got %q, want :8080", cfg.HTTPAddr)
	}
}

func TestLoad_MissingSecretFails(t *testing.T) {
	t.Setenv("LIVEKIT_URL", "ws://localhost:7880")
	t.Setenv("LIVEKIT_API_KEY", "devkey")
	t.Setenv("LIVEKIT_API_SECRET", "")

	if _, err := Load(); err == nil {
		t.Fatal("expected error for missing secret, got nil")
	}
}
```

- [ ] **Step 3: 테스트 실패 확인**

Run: `cd control-plane && go test ./internal/config/`
Expected: 컴파일 실패(`undefined: Load`).

- [ ] **Step 4: 구현 작성**

`control-plane/internal/config/config.go`:

```go
package config

import (
	"fmt"
	"os"
)

type Config struct {
	LiveKitURL       string
	LiveKitAPIKey    string
	LiveKitAPISecret string
	HTTPAddr         string
}

func Load() (*Config, error) {
	cfg := &Config{
		LiveKitURL:       os.Getenv("LIVEKIT_URL"),
		LiveKitAPIKey:    os.Getenv("LIVEKIT_API_KEY"),
		LiveKitAPISecret: os.Getenv("LIVEKIT_API_SECRET"),
		HTTPAddr:         os.Getenv("HTTP_ADDR"),
	}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = ":8080"
	}
	for name, v := range map[string]string{
		"LIVEKIT_URL":        cfg.LiveKitURL,
		"LIVEKIT_API_KEY":    cfg.LiveKitAPIKey,
		"LIVEKIT_API_SECRET": cfg.LiveKitAPISecret,
	} {
		if v == "" {
			return nil, fmt.Errorf("missing required env %s", name)
		}
	}
	return cfg, nil
}
```

- [ ] **Step 5: 테스트 통과 확인 후 커밋**

Run: `cd control-plane && go test ./internal/config/`
Expected: PASS.

```bash
git add control-plane/go.mod control-plane/internal/config/
git commit -m "feat: 제어 평면 설정 로딩 추가"
```

---

### Task 3: 액세스 토큰 발급

LiveKit 액세스 토큰(JWT)을 발급하는 단위를 만든다.

**Files:**
- Create: `control-plane/internal/token/token.go`
- Test: `control-plane/internal/token/token_test.go`

**Interfaces:**
- Consumes: `config.Config` 의 API key/secret.
- Produces:
  ```go
  type Issuer struct { /* apiKey, apiSecret */ }
  func NewIssuer(apiKey, apiSecret string) *Issuer
  // identity: 참가자 식별자, room: 룸명, ttl: 만료
  func (i *Issuer) Issue(identity, room string, ttl time.Duration) (string, error)
  ```

- [ ] **Step 1: SDK 의존성 추가**

Run: `cd control-plane && go get github.com/livekit/protocol/auth@latest`
Expected: `go.mod`/`go.sum` 갱신.

- [ ] **Step 2: 실패하는 테스트 작성**

`control-plane/internal/token/token_test.go`:

```go
package token

import (
	"testing"
	"time"

	"github.com/livekit/protocol/auth"
)

func TestIssue_ValidJWT(t *testing.T) {
	const key, secret = "devkey", "secret-32-chars-xxxxxxxxxxxxxxxxx"
	iss := NewIssuer(key, secret)

	jwt, err := iss.Issue("user-1", "room-a", time.Hour)
	if err != nil {
		t.Fatalf("Issue error: %v", err)
	}
	if jwt == "" {
		t.Fatal("empty token")
	}

	// 같은 secret 으로 검증되고 grant 가 room-a join 을 허용해야 한다.
	v, err := auth.ParseAPIToken(jwt)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	grant, err := v.Verify(secret)
	if err != nil {
		t.Fatalf("verify error: %v", err)
	}
	if grant.Video == nil || grant.Video.Room != "room-a" || !grant.Video.RoomJoin {
		t.Fatalf("unexpected grant: %+v", grant.Video)
	}
}
```

- [ ] **Step 3: 테스트 실패 확인**

Run: `cd control-plane && go test ./internal/token/`
Expected: 컴파일 실패(`undefined: NewIssuer`).

- [ ] **Step 4: 구현 작성**

`control-plane/internal/token/token.go`:

```go
package token

import (
	"time"

	"github.com/livekit/protocol/auth"
)

type Issuer struct {
	apiKey    string
	apiSecret string
}

func NewIssuer(apiKey, apiSecret string) *Issuer {
	return &Issuer{apiKey: apiKey, apiSecret: apiSecret}
}

func (i *Issuer) Issue(identity, room string, ttl time.Duration) (string, error) {
	at := auth.NewAccessToken(i.apiKey, i.apiSecret)
	at.AddGrant(&auth.VideoGrant{
		RoomJoin: true,
		Room:     room,
	}).
		SetIdentity(identity).
		SetValidFor(ttl)
	return at.ToJWT()
}
```

> 주의: `auth` API 시그니처(`ParseAPIToken`/`Verify`, `SetValidFor`)는 SDK 버전에 따라 이름이 다를 수 있다. `go doc github.com/livekit/protocol/auth` 로 설치된 버전의 정확한 시그니처를 확인하고 테스트와 구현을 맞춘다.

- [ ] **Step 5: 테스트 통과 확인 후 커밋**

Run: `cd control-plane && go test ./internal/token/`
Expected: PASS.

```bash
git add control-plane/internal/token/ control-plane/go.mod control-plane/go.sum
git commit -m "feat: LiveKit 액세스 토큰 발급 추가"
```

---

### Task 4: 룸 서비스(LiveKit RoomService 래핑)

룸 생성/조회/종료를 추상화한 인터페이스와 LiveKit 구현을 만든다. 테스트는 fake 구현으로 한다.

**Files:**
- Create: `control-plane/internal/room/room.go`
- Create: `control-plane/internal/room/livekit.go`
- Test: `control-plane/internal/room/room_test.go`

**Interfaces:**
- Consumes: `config.Config`(LiveKit URL/key/secret).
- Produces:
  ```go
  type RoomType string
  const (
      TypeInteractive RoomType = "interactive"
      TypeBroadcast   RoomType = "broadcast"
  )
  type Room struct { Name string; Type RoomType }
  type Service interface {
      Create(ctx context.Context, name string, t RoomType) (*Room, error)
      List(ctx context.Context) ([]Room, error)
      Delete(ctx context.Context, name string) error
  }
  // LiveKit 백엔드 구현
  func NewLiveKitService(url, apiKey, apiSecret string) Service
  ```

- [ ] **Step 1: 도메인 타입과 인터페이스 + 실패 테스트 작성**

`control-plane/internal/room/room.go`:

```go
package room

import "context"

type RoomType string

const (
	TypeInteractive RoomType = "interactive"
	TypeBroadcast   RoomType = "broadcast"
)

type Room struct {
	Name string
	Type RoomType
}

type Service interface {
	Create(ctx context.Context, name string, t RoomType) (*Room, error)
	List(ctx context.Context) ([]Room, error)
	Delete(ctx context.Context, name string) error
}
```

`control-plane/internal/room/room_test.go` — fake 를 통해 호출 의미를 고정한다(룸 타입 기본값/검증은 이후 핸들러에서 다룬다. 여기서는 인터페이스 계약만 테스트):

```go
package room

import (
	"context"
	"errors"
	"testing"
)

// fakeService 는 Service 계약이 핸들러에서 모킹 가능함을 보증하기 위한 테스트 더블.
type fakeService struct {
	created []Room
	delErr  error
}

func (f *fakeService) Create(_ context.Context, name string, t RoomType) (*Room, error) {
	r := Room{Name: name, Type: t}
	f.created = append(f.created, r)
	return &r, nil
}
func (f *fakeService) List(context.Context) ([]Room, error) { return f.created, nil }
func (f *fakeService) Delete(_ context.Context, name string) error {
	return f.delErr
}

func TestFakeService_SatisfiesInterface(t *testing.T) {
	var s Service = &fakeService{}
	r, err := s.Create(context.Background(), "room-a", TypeInteractive)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if r.Name != "room-a" || r.Type != TypeInteractive {
		t.Fatalf("unexpected room: %+v", r)
	}
	got, _ := s.List(context.Background())
	if len(got) != 1 {
		t.Fatalf("want 1 room, got %d", len(got))
	}
}

func TestFakeService_DeleteError(t *testing.T) {
	var s Service = &fakeService{delErr: errors.New("boom")}
	if err := s.Delete(context.Background(), "x"); err == nil {
		t.Fatal("expected delete error")
	}
}
```

- [ ] **Step 2: 테스트 동작 확인**

`room_test.go` 만 있고 `room.go` 가 없는 상태에서 실행하면 컴파일 실패한다. Step 1 에서 두 파일을 함께 작성했다면 이 인터페이스 계약 테스트(타입/메서드 시그니처가 컴파일되고 fake 가 `Service` 를 만족)는 PASS 한다. 이 작업은 타입·인터페이스 정의가 목적이므로 "fake 가 인터페이스를 만족하고 호출 의미가 고정되는지"를 컴파일+테스트로 검증하는 것이 실패 단계의 역할이다.

Run: `cd control-plane && go test ./internal/room/`
Expected: PASS (타입 정의 누락 시 컴파일 실패 → `room.go` 작성으로 해소).

- [ ] **Step 3: LiveKit 구현 작성**

Run: `cd control-plane && go get github.com/livekit/server-sdk-go/v2@latest`

`control-plane/internal/room/livekit.go`:

```go
package room

import (
	"context"

	lksdk "github.com/livekit/server-sdk-go/v2"
	"github.com/livekit/protocol/livekit"
)

type liveKitService struct {
	client *lksdk.RoomServiceClient
}

func NewLiveKitService(url, apiKey, apiSecret string) Service {
	return &liveKitService{
		client: lksdk.NewRoomServiceClient(url, apiKey, apiSecret),
	}
}

func (s *liveKitService) Create(ctx context.Context, name string, t RoomType) (*Room, error) {
	// 룸 타입은 LiveKit metadata 로 보관한다(LiveKit 자체엔 타입 개념이 없음).
	_, err := s.client.CreateRoom(ctx, &livekit.CreateRoomRequest{
		Name:     name,
		Metadata: string(t),
	})
	if err != nil {
		return nil, err
	}
	return &Room{Name: name, Type: t}, nil
}

func (s *liveKitService) List(ctx context.Context) ([]Room, error) {
	resp, err := s.client.ListRooms(ctx, &livekit.ListRoomsRequest{})
	if err != nil {
		return nil, err
	}
	rooms := make([]Room, 0, len(resp.Rooms))
	for _, r := range resp.Rooms {
		t := RoomType(r.Metadata)
		if t == "" {
			t = TypeInteractive
		}
		rooms = append(rooms, Room{Name: r.Name, Type: t})
	}
	return rooms, nil
}

func (s *liveKitService) Delete(ctx context.Context, name string) error {
	_, err := s.client.DeleteRoom(ctx, &livekit.DeleteRoomRequest{Room: name})
	return err
}
```

> 주의: `CreateRoomRequest`/`ListRoomsRequest` 필드와 `NewRoomServiceClient` 시그니처는 SDK v2 버전에 따라 다를 수 있다. `go doc github.com/livekit/server-sdk-go/v2.RoomServiceClient` 로 확인 후 맞춘다.

- [ ] **Step 4: 컴파일·테스트 통과 확인**

Run: `cd control-plane && go build ./... && go test ./internal/room/`
Expected: 빌드 성공, 테스트 PASS.

- [ ] **Step 5: 커밋**

```bash
git add control-plane/internal/room/ control-plane/go.mod control-plane/go.sum
git commit -m "feat: 룸 서비스 인터페이스와 LiveKit 구현 추가"
```

---

### Task 5: 인증(MVP 정적 provider, 인터페이스 추상화)

설정 기반 정적 사용자 인증을 만든다. provider 를 인터페이스로 두어 향후 SSO 교체에 대비한다.

**Files:**
- Create: `control-plane/internal/auth/auth.go`
- Test: `control-plane/internal/auth/auth_test.go`

**Interfaces:**
- Consumes: 환경변수 `AUTH_USERS`(형식 `user1:pass1,user2:pass2`).
- Produces:
  ```go
  type Authenticator interface {
      Authenticate(username, password string) (identity string, ok bool)
  }
  func NewStaticAuth(spec string) Authenticator // spec: "u1:p1,u2:p2"
  ```

- [ ] **Step 1: 실패하는 테스트 작성**

`control-plane/internal/auth/auth_test.go`:

```go
package auth

import "testing"

func TestStaticAuth(t *testing.T) {
	a := NewStaticAuth("alice:wonderland,bob:builder")

	if id, ok := a.Authenticate("alice", "wonderland"); !ok || id != "alice" {
		t.Fatalf("alice should authenticate, got id=%q ok=%v", id, ok)
	}
	if _, ok := a.Authenticate("alice", "wrong"); ok {
		t.Fatal("wrong password should fail")
	}
	if _, ok := a.Authenticate("carol", "x"); ok {
		t.Fatal("unknown user should fail")
	}
}
```

- [ ] **Step 2: 테스트 실패 확인**

Run: `cd control-plane && go test ./internal/auth/`
Expected: 컴파일 실패(`undefined: NewStaticAuth`).

- [ ] **Step 3: 구현 작성**

`control-plane/internal/auth/auth.go`:

```go
package auth

import "strings"

type Authenticator interface {
	Authenticate(username, password string) (identity string, ok bool)
}

type staticAuth struct {
	users map[string]string // username -> password
}

func NewStaticAuth(spec string) Authenticator {
	users := make(map[string]string)
	for _, pair := range strings.Split(spec, ",") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		u, p, found := strings.Cut(pair, ":")
		if found {
			users[u] = p
		}
	}
	return &staticAuth{users: users}
}

func (a *staticAuth) Authenticate(username, password string) (string, bool) {
	want, ok := a.users[username]
	if !ok || want != password {
		return "", false
	}
	return username, true
}
```

- [ ] **Step 4: 테스트 통과 확인**

Run: `cd control-plane && go test ./internal/auth/`
Expected: PASS.

- [ ] **Step 5: 커밋**

```bash
git add control-plane/internal/auth/
git commit -m "feat: 정적 사용자 인증 provider 추가"
```

---

### Task 6: HTTP API(로그인·룸 생성·토큰 발급)

chi 라우터로 API 를 묶는다. `POST /api/login`(자격 검증), `POST /api/rooms`(룸 생성), `POST /api/rooms/{room}/token`(토큰 발급).

**Files:**
- Create: `control-plane/internal/api/api.go`
- Test: `control-plane/internal/api/api_test.go`

**Interfaces:**
- Consumes: `auth.Authenticator`, `room.Service`, `token.Issuer`.
- Produces:
  ```go
  func NewRouter(a auth.Authenticator, rooms room.Service, iss *token.Issuer) http.Handler
  ```
  - `POST /api/login`  body `{username,password}` → 200 `{identity}` | 401
  - `POST /api/rooms`  body `{name,type}` → 201 `{name,type}` (type 미지정 시 "interactive")
  - `POST /api/rooms/{room}/token` body `{identity}` → 200 `{token}` | 400 (LiveKit URL 은 프론트가 자체 env 에서 가져오므로 응답에 포함하지 않는다)

- [ ] **Step 1: chi 추가 + 실패 테스트 작성**

Run: `cd control-plane && go get github.com/go-chi/chi/v5@latest`

`control-plane/internal/api/api_test.go`:

```go
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iacloud/super-meeting/control-plane/internal/room"
	"github.com/iacloud/super-meeting/control-plane/internal/token"
)

type fakeAuth struct{}

func (fakeAuth) Authenticate(u, p string) (string, bool) {
	return u, u == "alice" && p == "pw"
}

type fakeRooms struct{ created []room.Room }

func (f *fakeRooms) Create(_ context.Context, name string, t room.RoomType) (*room.Room, error) {
	r := room.Room{Name: name, Type: t}
	f.created = append(f.created, r)
	return &r, nil
}
func (f *fakeRooms) List(context.Context) ([]room.Room, error) { return f.created, nil }
func (f *fakeRooms) Delete(context.Context, string) error      { return nil }

func newTestRouter() http.Handler {
	iss := token.NewIssuer("k", "secret-32-chars-xxxxxxxxxxxxxxxxx")
	return NewRouter(fakeAuth{}, &fakeRooms{}, iss)
}

func post(t *testing.T, h http.Handler, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestLogin_OK(t *testing.T) {
	rec := post(t, newTestRouter(), "/api/login",
		map[string]string{"username": "alice", "password": "pw"})
	if rec.Code != 200 {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body)
	}
}

func TestLogin_BadCreds(t *testing.T) {
	rec := post(t, newTestRouter(), "/api/login",
		map[string]string{"username": "alice", "password": "nope"})
	if rec.Code != 401 {
		t.Fatalf("want 401, got %d", rec.Code)
	}
}

func TestCreateRoom_DefaultsToInteractive(t *testing.T) {
	rec := post(t, newTestRouter(), "/api/rooms",
		map[string]string{"name": "room-a"})
	if rec.Code != 201 {
		t.Fatalf("want 201, got %d: %s", rec.Code, rec.Body)
	}
	var got map[string]string
	json.Unmarshal(rec.Body.Bytes(), &got)
	if got["type"] != "interactive" {
		t.Fatalf("want interactive, got %q", got["type"])
	}
}

func TestIssueToken_OK(t *testing.T) {
	rec := post(t, newTestRouter(), "/api/rooms/room-a/token",
		map[string]string{"identity": "alice"})
	if rec.Code != 200 {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body)
	}
	var got map[string]string
	json.Unmarshal(rec.Body.Bytes(), &got)
	if got["token"] == "" {
		t.Fatal("empty token in response")
	}
}

func TestIssueToken_MissingIdentity(t *testing.T) {
	rec := post(t, newTestRouter(), "/api/rooms/room-a/token",
		map[string]string{})
	if rec.Code != 400 {
		t.Fatalf("want 400, got %d", rec.Code)
	}
}
```

- [ ] **Step 2: 테스트 실패 확인**

Run: `cd control-plane && go test ./internal/api/`
Expected: 컴파일 실패(`undefined: NewRouter`).

- [ ] **Step 3: 구현 작성**

`control-plane/internal/api/api.go`:

```go
package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/iacloud/super-meeting/control-plane/internal/auth"
	"github.com/iacloud/super-meeting/control-plane/internal/room"
	"github.com/iacloud/super-meeting/control-plane/internal/token"
)

func NewRouter(a auth.Authenticator, rooms room.Service, iss *token.Issuer) http.Handler {
	r := chi.NewRouter()
	r.Post("/api/login", loginHandler(a))
	r.Post("/api/rooms", createRoomHandler(rooms))
	r.Post("/api/rooms/{room}/token", tokenHandler(iss))
	return r
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func loginHandler(a auth.Authenticator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Username, Password string }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]string{"error": "bad request"})
			return
		}
		id, ok := a.Authenticate(body.Username, body.Password)
		if !ok {
			writeJSON(w, 401, map[string]string{"error": "invalid credentials"})
			return
		}
		writeJSON(w, 200, map[string]string{"identity": id})
	}
}

func createRoomHandler(rooms room.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Name string `json:"name"`
			Type string `json:"type"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Name == "" {
			writeJSON(w, 400, map[string]string{"error": "name required"})
			return
		}
		t := room.RoomType(body.Type)
		if t != room.TypeInteractive && t != room.TypeBroadcast {
			t = room.TypeInteractive
		}
		created, err := rooms.Create(r.Context(), body.Name, t)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 201, map[string]string{"name": created.Name, "type": string(created.Type)})
	}
}

func tokenHandler(iss *token.Issuer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roomName := chi.URLParam(r, "room")
		var body struct {
			Identity string `json:"identity"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Identity == "" {
			writeJSON(w, 400, map[string]string{"error": "identity required"})
			return
		}
		jwt, err := iss.Issue(body.Identity, roomName, time.Hour)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]string{"token": jwt})
	}
}
```

- [ ] **Step 4: 테스트 통과 확인**

Run: `cd control-plane && go test ./internal/api/`
Expected: PASS (5개 테스트).

- [ ] **Step 5: 커밋**

```bash
git add control-plane/internal/api/ control-plane/go.mod control-plane/go.sum
git commit -m "feat: 로그인·룸 생성·토큰 발급 HTTP API 추가"
```

---

### Task 7: LiveKit webhook 수신 + main 조립

webhook 엔드포인트를 추가하고 `main.go` 로 전체를 조립해 서버를 띄운다.

**Files:**
- Modify: `control-plane/internal/api/api.go` (webhook 라우트 추가)
- Create: `control-plane/internal/api/webhook.go`
- Test: `control-plane/internal/api/webhook_test.go`
- Create: `control-plane/cmd/server/main.go`

**Interfaces:**
- Consumes: `room.Service`, `config.Config`.
- Produces: `POST /webhook/livekit` — LiveKit 이벤트(JSON)를 200 으로 수신·로깅. 미디어 상태의 단일 출처는 LiveKit 이므로 1단계에서는 로깅만 한다(영속화는 2단계).
  - `NewRouter` 시그니처에 webhook 핸들러를 추가: `NewRouter(a, rooms, iss, webhookLog *slog.Logger)` — 기존 호출부와 테스트를 함께 수정한다.

- [ ] **Step 1: 실패하는 webhook 테스트 작성**

`control-plane/internal/api/webhook_test.go`:

```go
package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWebhook_Returns200(t *testing.T) {
	h := newTestRouter()
	body := `{"event":"room_started","room":{"name":"room-a"}}`
	req := httptest.NewRequest("POST", "/webhook/livekit", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/webhook+json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
}
```

- [ ] **Step 2: `newTestRouter` 와 `NewRouter` 시그니처 갱신, 테스트 실패 확인**

`api_test.go` 의 `newTestRouter` 를 다음으로 수정:

```go
func newTestRouter() http.Handler {
	iss := token.NewIssuer("k", "secret-32-chars-xxxxxxxxxxxxxxxxx")
	return NewRouter(fakeAuth{}, &fakeRooms{}, iss, slog.New(slog.NewTextHandler(io.Discard, nil)))
}
```

`api_test.go` import 에 `"io"`, `"log/slog"` 추가.

Run: `cd control-plane && go test ./internal/api/`
Expected: 컴파일 실패(`NewRouter` 인자 수 불일치, webhook 라우트 없음).

- [ ] **Step 3: webhook 핸들러 + 라우터 갱신 구현**

`control-plane/internal/api/webhook.go`:

```go
package api

import (
	"io"
	"log/slog"
	"net/http"
)

func webhookHandler(logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1단계: 서명 검증과 영속화는 2단계로 미루고 수신·로깅만 한다.
		payload, _ := io.ReadAll(r.Body)
		logger.Info("livekit webhook", "payload", string(payload))
		w.WriteHeader(http.StatusOK)
	}
}
```

`api.go` 의 `NewRouter` 를 수정:

```go
import (
	// ...기존 import...
	"log/slog"
)

func NewRouter(a auth.Authenticator, rooms room.Service, iss *token.Issuer, logger *slog.Logger) http.Handler {
	r := chi.NewRouter()
	r.Post("/api/login", loginHandler(a))
	r.Post("/api/rooms", createRoomHandler(rooms))
	r.Post("/api/rooms/{room}/token", tokenHandler(iss))
	r.Post("/webhook/livekit", webhookHandler(logger))
	return r
}
```

- [ ] **Step 4: 테스트 통과 확인**

Run: `cd control-plane && go test ./internal/api/`
Expected: PASS (기존 5 + webhook 1).

- [ ] **Step 5: main 조립 + 빌드 확인**

`control-plane/cmd/server/main.go`:

```go
package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/iacloud/super-meeting/control-plane/internal/api"
	"github.com/iacloud/super-meeting/control-plane/internal/auth"
	"github.com/iacloud/super-meeting/control-plane/internal/config"
	"github.com/iacloud/super-meeting/control-plane/internal/room"
	"github.com/iacloud/super-meeting/control-plane/internal/token"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config", "err", err)
		os.Exit(1)
	}

	a := auth.NewStaticAuth(os.Getenv("AUTH_USERS"))
	rooms := room.NewLiveKitService(cfg.LiveKitURL, cfg.LiveKitAPIKey, cfg.LiveKitAPISecret)
	iss := token.NewIssuer(cfg.LiveKitAPIKey, cfg.LiveKitAPISecret)

	handler := api.NewRouter(a, rooms, iss, logger)

	logger.Info("listening", "addr", cfg.HTTPAddr)
	if err := http.ListenAndServe(cfg.HTTPAddr, handler); err != nil {
		logger.Error("server", "err", err)
		os.Exit(1)
	}
}
```

Run: `cd control-plane && go build ./... && go vet ./...`
Expected: 성공.

```bash
git add control-plane/
git commit -m "feat: webhook 수신과 서버 main 조립 추가"
```

---

### Task 8: 프론트 스캐폴드 + 토큰 API 클라이언트

Vite + React + TS 프로젝트를 만들고 제어 평면 API 를 호출하는 클라이언트를 작성한다.

**Files:**
- Create: `web/` (Vite 스캐폴드)
- Create: `web/src/api.ts`
- Test: `web/src/api.test.ts`
- Create: `web/.env.example`

**Interfaces:**
- Consumes: 제어 평면 `POST /api/login`, `POST /api/rooms/{room}/token`. LiveKit URL.
- Produces:
  ```ts
  export async function login(username: string, password: string): Promise<string> // returns identity
  export async function getToken(room: string, identity: string): Promise<string>  // returns JWT
  export const LIVEKIT_URL: string // from import.meta.env.VITE_LIVEKIT_URL
  ```

- [ ] **Step 1: 스캐폴드 + 의존성**

Run (모노레포 루트에서 시작 — `web/` 디렉토리가 아직 없으므로 스캐폴드가 생성한다):
```bash
cd /Users/nathan/workspace/my_app/super-meeting
npm create vite@latest web -- --template react-ts
cd web
npm install
npm install livekit-client @livekit/components-react @livekit/components-styles
npm install -D vitest
```
Expected: `web/package.json`, `web/src/` 생성.

`web/.env.example`:
```
VITE_API_BASE=http://localhost:8080
VITE_LIVEKIT_URL=ws://localhost:7880
```

`web/package.json` 의 scripts 에 `"test": "vitest run"` 추가.

- [ ] **Step 2: 실패하는 테스트 작성**

`web/src/api.test.ts`:

```ts
import { describe, it, expect, vi, beforeEach } from "vitest";
import { login, getToken } from "./api";

beforeEach(() => {
  vi.restoreAllMocks();
});

describe("login", () => {
  it("returns identity on 200", async () => {
    vi.stubGlobal("fetch", vi.fn(async () =>
      new Response(JSON.stringify({ identity: "alice" }), { status: 200 })
    ));
    await expect(login("alice", "pw")).resolves.toBe("alice");
  });

  it("throws on 401", async () => {
    vi.stubGlobal("fetch", vi.fn(async () =>
      new Response(JSON.stringify({ error: "invalid" }), { status: 401 })
    ));
    await expect(login("alice", "bad")).rejects.toThrow();
  });
});

describe("getToken", () => {
  it("returns jwt on 200", async () => {
    vi.stubGlobal("fetch", vi.fn(async () =>
      new Response(JSON.stringify({ token: "jwt-xyz" }), { status: 200 })
    ));
    await expect(getToken("room-a", "alice")).resolves.toBe("jwt-xyz");
  });
});
```

- [ ] **Step 3: 테스트 실패 확인**

Run: `cd web && npm test`
Expected: FAIL (`./api` 없음).

- [ ] **Step 4: 구현 작성**

`web/src/api.ts`:

```ts
const API_BASE = import.meta.env.VITE_API_BASE ?? "http://localhost:8080";
export const LIVEKIT_URL = import.meta.env.VITE_LIVEKIT_URL ?? "ws://localhost:7880";

async function postJSON(path: string, body: unknown): Promise<any> {
  const res = await fetch(`${API_BASE}${path}`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  if (!res.ok) {
    throw new Error(`request failed: ${res.status}`);
  }
  return res.json();
}

export async function login(username: string, password: string): Promise<string> {
  const data = await postJSON("/api/login", { username, password });
  return data.identity;
}

export async function getToken(room: string, identity: string): Promise<string> {
  const data = await postJSON(`/api/rooms/${encodeURIComponent(room)}/token`, { identity });
  return data.token;
}
```

- [ ] **Step 5: 테스트 통과 확인 후 커밋**

Run: `cd web && npm test`
Expected: PASS.

```bash
git add web/package.json web/package-lock.json web/.env.example web/src/api.ts web/src/api.test.ts web/vite.config.ts web/tsconfig*.json web/index.html
git commit -m "feat: 프론트 스캐폴드와 토큰 API 클라이언트 추가"
```

---

### Task 9: 프론트 회의 화면(로그인 → 룸 연결 → 비디오 그리드)

LiveKit Components 로 회의 UI 를 구성한다.

**Files:**
- Modify: `web/src/App.tsx`
- Create: `web/src/MeetingRoom.tsx`
- Create: `web/src/JoinForm.tsx`

**Interfaces:**
- Consumes: `login`, `getToken`, `LIVEKIT_URL` (from `api.ts`); `LiveKitRoom`, `VideoConference` (from `@livekit/components-react`).
- Produces: 동작하는 SPA — 사용자가 룸명/사용자명/비밀번호를 입력하면 로그인→토큰 발급→LiveKit 룸 연결→화면 공유 포함 회의 UI 표시.

- [ ] **Step 1: JoinForm 작성**

`web/src/JoinForm.tsx`:

```tsx
import { useState } from "react";

type Props = {
  onJoin: (room: string, username: string, password: string) => void;
  error?: string;
};

export function JoinForm({ onJoin, error }: Props) {
  const [room, setRoom] = useState("");
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");

  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        onJoin(room, username, password);
      }}
      style={{ display: "grid", gap: 8, maxWidth: 320, margin: "10vh auto" }}
    >
      <h1>super-meeting</h1>
      <input placeholder="회의방 이름" value={room} onChange={(e) => setRoom(e.target.value)} required />
      <input placeholder="사용자명" value={username} onChange={(e) => setUsername(e.target.value)} required />
      <input placeholder="비밀번호" type="password" value={password} onChange={(e) => setPassword(e.target.value)} required />
      <button type="submit">참가</button>
      {error && <p style={{ color: "crimson" }}>{error}</p>}
    </form>
  );
}
```

- [ ] **Step 2: MeetingRoom 작성**

`web/src/MeetingRoom.tsx`:

```tsx
import { LiveKitRoom, VideoConference } from "@livekit/components-react";
import "@livekit/components-styles";
import { LIVEKIT_URL } from "./api";

type Props = {
  token: string;
  onLeave: () => void;
};

export function MeetingRoom({ token, onLeave }: Props) {
  return (
    <LiveKitRoom
      token={token}
      serverUrl={LIVEKIT_URL}
      connect={true}
      onDisconnected={onLeave}
      data-lk-theme="default"
      style={{ height: "100vh" }}
    >
      <VideoConference />
    </LiveKitRoom>
  );
}
```

- [ ] **Step 3: App 조립**

`web/src/App.tsx`:

```tsx
import { useState } from "react";
import { JoinForm } from "./JoinForm";
import { MeetingRoom } from "./MeetingRoom";
import { login, getToken } from "./api";

export default function App() {
  const [token, setToken] = useState<string | null>(null);
  const [error, setError] = useState<string>();

  async function handleJoin(room: string, username: string, password: string) {
    setError(undefined);
    try {
      const identity = await login(username, password);
      const jwt = await getToken(room, identity);
      setToken(jwt);
    } catch {
      setError("로그인 또는 토큰 발급에 실패했습니다.");
    }
  }

  if (token) {
    return <MeetingRoom token={token} onLeave={() => setToken(null)} />;
  }
  return <JoinForm onJoin={handleJoin} error={error} />;
}
```

- [ ] **Step 4: 빌드·타입 체크**

Run: `cd web && npm run build`
Expected: 타입 에러 없이 `dist/` 생성.

- [ ] **Step 5: 커밋**

```bash
git add web/src/
git commit -m "feat: 회의 참가 폼과 LiveKit 회의 화면 추가"
```

---

### Task 10: 컨테이너화 + K8s 배포 매니페스트

제어 평면을 컨테이너로 빌드하고, LiveKit(Helm) + 제어 평면 + 프론트를 K8s 에 배포하는 매니페스트를 만든다.

**Files:**
- Create: `control-plane/Dockerfile`
- Create: `web/Dockerfile`, `web/nginx.conf`
- Create: `deploy/k8s/livekit-values.yaml`
- Create: `deploy/k8s/control-plane.yaml`
- Create: `deploy/k8s/web.yaml`
- Create: `deploy/k8s/README.md`

**Interfaces:**
- Consumes: Task 1~9 의 빌드 산출물.
- Produces: `kubectl apply` 로 배포 가능한 매니페스트와 LiveKit Helm values. LiveKit API 비밀은 K8s Secret 으로 주입.

- [ ] **Step 1: 제어 평면 Dockerfile (멀티스테이지)**

`control-plane/Dockerfile`:

```dockerfile
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/server ./cmd/server

FROM gcr.io/distroless/static-debian12
COPY --from=build /bin/server /server
EXPOSE 8080
ENTRYPOINT ["/server"]
```

Run: `cd control-plane && docker build -t super-meeting/control-plane:dev .`
Expected: 이미지 빌드 성공.

- [ ] **Step 2: 프론트 Dockerfile + nginx**

`web/nginx.conf`:

```nginx
server {
  listen 80;
  root /usr/share/nginx/html;
  index index.html;
  location / {
    try_files $uri $uri/ /index.html;
  }
}
```

`web/Dockerfile`:

```dockerfile
FROM node:20-alpine AS build
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM nginx:1.27-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
```

Run: `cd web && docker build -t super-meeting/web:dev .`
Expected: 이미지 빌드 성공.

- [ ] **Step 3: LiveKit Helm values**

`deploy/k8s/livekit-values.yaml`:

```yaml
# helm repo add livekit https://helm.livekit.io
# helm install livekit livekit/livekit-server -f deploy/k8s/livekit-values.yaml
replicaCount: 2
livekit:
  keys:
    devkey: devsecret-at-least-32-chars-long-xxxxx   # 운영에서는 Secret/SealedSecret 으로 대체
  redis:
    address: redis-master:6379
  rtc:
    use_external_ip: true
    port_range_start: 50000
    port_range_end: 60000
loadBalancer:
  type: ClusterIP
```

`deploy/k8s/README.md` 에 Redis(예: bitnami redis 차트) 와 LiveKit 차트 설치 순서, 운영용 Secret 적용법을 적는다.

- [ ] **Step 4: 제어 평면 + 프론트 매니페스트**

`deploy/k8s/control-plane.yaml`:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: control-plane-secrets
type: Opaque
stringData:
  LIVEKIT_API_KEY: devkey
  LIVEKIT_API_SECRET: devsecret-at-least-32-chars-long-xxxxx
  AUTH_USERS: "alice:wonderland,bob:builder"
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: control-plane
spec:
  replicas: 2
  selector:
    matchLabels: { app: control-plane }
  template:
    metadata:
      labels: { app: control-plane }
    spec:
      containers:
        - name: control-plane
          image: super-meeting/control-plane:dev
          ports: [{ containerPort: 8080 }]
          env:
            - { name: LIVEKIT_URL, value: "ws://livekit:7880" }
            - { name: HTTP_ADDR, value: ":8080" }
          envFrom:
            - secretRef: { name: control-plane-secrets }
---
apiVersion: v1
kind: Service
metadata:
  name: control-plane
spec:
  selector: { app: control-plane }
  ports: [{ port: 8080, targetPort: 8080 }]
```

`deploy/k8s/web.yaml`:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
spec:
  replicas: 2
  selector:
    matchLabels: { app: web }
  template:
    metadata:
      labels: { app: web }
    spec:
      containers:
        - name: web
          image: super-meeting/web:dev
          ports: [{ containerPort: 80 }]
---
apiVersion: v1
kind: Service
metadata:
  name: web
spec:
  selector: { app: web }
  ports: [{ port: 80, targetPort: 80 }]
```

> 주의: 프론트는 빌드 시점에 `VITE_API_BASE`/`VITE_LIVEKIT_URL` 이 정적으로 박힌다. 실제 배포 도메인(Ingress) 주소로 `web` 이미지를 빌드하거나, 런타임 주입 방식(예: env.js)을 도입한다. Ingress/TLS(WSS) 구성은 `deploy/k8s/README.md` 에 기록한다.

- [ ] **Step 5: 매니페스트 유효성 검증 후 커밋**

Run: `kubectl apply --dry-run=client -f deploy/k8s/control-plane.yaml -f deploy/k8s/web.yaml`
Expected: 검증 통과(클러스터 없이 client dry-run).

```bash
git add control-plane/Dockerfile web/Dockerfile web/nginx.conf deploy/k8s/
git commit -m "feat: 컨테이너 이미지와 K8s 배포 매니페스트 추가"
```

---

### Task 11: E2E 통합 검증(50명 회의 동작 확인)

로컬에서 전체 스택을 띄워 다중 참가자 회의가 동작하는지 확인하고, 검증 절차를 문서화한다.

**Files:**
- Create: `docs/superpowers/verification/2026-06-23-core-meeting-e2e.md`

**Interfaces:**
- Consumes: 전체 스택(LiveKit, 제어 평면, 프론트).
- Produces: 재현 가능한 수동 E2E 검증 절차서와 통과 기록.

- [ ] **Step 1: 전체 스택 로컬 기동**

Run:
```bash
cd deploy/dev && docker compose up -d
cd ../../control-plane && set -a && source ../deploy/dev/.env && AUTH_USERS="alice:wonderland,bob:builder" go run ./cmd/server &
cd ../web && cp .env.example .env && npm run dev
```
Expected: LiveKit(:7880), 제어 평면(:8080), 프론트(:5173)가 모두 기동.

- [ ] **Step 2: API 경로 스모크 테스트**

Run:
```bash
curl -fsS -XPOST localhost:8080/api/login -H 'content-type: application/json' -d '{"username":"alice","password":"wonderland"}'
curl -fsS -XPOST localhost:8080/api/rooms -H 'content-type: application/json' -d '{"name":"daily"}'
curl -fsS -XPOST localhost:8080/api/rooms/daily/token -H 'content-type: application/json' -d '{"identity":"alice"}'
```
Expected: 각각 `{"identity":"alice"}`, `{"name":"daily","type":"interactive"}`, `{"token":"<jwt>"}`.

- [ ] **Step 3: 2인 브라우저 회의 확인**

브라우저 탭 2개(또는 시크릿 창)에서 `http://localhost:5173` 접속 → 같은 방 `daily` 로 서로 다른 사용자명으로 참가. 양쪽에서 상대 영상/음성이 보이고, 한쪽에서 화면 공유 시 다른 쪽에 표시되는지 확인.
Expected: 양방향 영상/음성 + 화면 공유 동작.

- [ ] **Step 4: 다인 부하 약식 확인**

LiveKit `lk` CLI(`lk load-test`)로 동일 방에 다수 시뮬레이션 참가자를 붙여 다인 시 안정성을 약식 확인한다. 예:
```bash
lk load-test --url ws://localhost:7880 --api-key devkey --api-secret devsecret-at-least-32-chars-long-xxxxx --room daily --video-publishers 5 --subscribers 45
```
Expected: 50개 연결이 안정적으로 유지(로컬 자원 한도 내). 본격 50명+ 부하·수평 확장 검증은 K8s 배포 후 별도로 수행하며, 이 한계를 문서에 명시한다.

- [ ] **Step 5: 검증 결과 문서화 후 커밋**

`docs/superpowers/verification/2026-06-23-core-meeting-e2e.md` 에 위 절차와 실제 관측 결과(스크린샷/로그 요약)를 기록한다.

```bash
git add docs/superpowers/verification/
git commit -m "docs: 코어 회의 E2E 검증 절차와 결과 기록"
```

---

## 완료 기준 (1단계)

- 사용자가 브라우저에서 로그인 후 같은 방에 참가하면 서로의 영상/음성이 보인다.
- 화면 공유가 동작한다.
- 룸 생성 시 타입 필드가 기록된다(기본 `interactive`).
- 제어 평면은 컨테이너로 빌드되고 K8s 매니페스트로 배포 가능하다.
- 모든 Go 단위 테스트와 프론트 단위 테스트가 통과한다.

## 2단계 이후로 미룬 것 (이 플랜 범위 밖)

- 텍스트 채팅 + PostgreSQL 영속화 (2단계)
- webhook 서명 검증과 이벤트 영속화 (2단계)
- 녹화/다시보기: LiveKit Egress + 오브젝트 스토리지 (3단계)
- 가상배경·실시간 자막·회의 요약: Python AI 에이전트 (4단계)
- SSO/OIDC 인증으로 정적 인증 대체
- 특강형(HLS 브로드캐스트): 룸 타입 `broadcast` + Egress HLS + CDN (향후)
