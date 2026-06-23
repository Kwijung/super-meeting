# 녹화/다시보기(Phase 3) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 인증 참가자가 회의 중 수동으로 녹화를 시작/중지하면 LiveKit Room Composite Egress가 룸 전체를 단일 mp4로 MinIO에 저장하고, webhook(서명 검증)으로 완료를 감지해 PostgreSQL에 메타데이터를 기록하며, presigned URL로 다시보기를 제공한다.

**Architecture:** 제어평면이 LiveKit EgressClient로 Room Composite egress를 시작/중지하고 `recordings` 행으로 상태를 추적한다. Egress(별도 서비스)가 룸을 합성해 MinIO에 직접 업로드한다. 완료는 비동기이므로 LiveKit이 보내는 egress webhook(서명 검증)으로 상태를 `completed`/`failed`로 전이한다. 다시보기는 MinIO presigned GET URL로 제공한다. 녹화 시작/완료는 Phase 2 broadcaster(데이터 채널)로 룸에 알린다.

**Tech Stack:** Go 1.26 (control-plane), LiveKit server-sdk-go/v2 (EgressClient + webhook receiver), minio-go/v7 (presigned URL), pgx/v5 + sqlc + golang-migrate (PostgreSQL), chi/v5, LiveKit Egress 서비스 + MinIO (인프라), TypeScript + React (프론트).

## Global Constraints

- Go: 1.26 이상. 모듈 경로 `github.com/iacloud/super-meeting/control-plane`.
- 기존 고정 의존성 유지: `github.com/livekit/protocol v1.46.0`, `github.com/livekit/server-sdk-go/v2 v2.16.6`, `github.com/go-chi/chi/v5`, `github.com/jackc/pgx/v5`, `github.com/golang-migrate/migrate/v4`, `github.com/google/uuid`. `go build ./...`로 호환 확인.
- 신규 의존성: `github.com/minio/minio-go/v7`. sqlc 생성 코드는 커밋.
- 녹화는 **Room Composite Egress**, 출력은 **MP4 단일 파일**을 MinIO(S3 호환)에.
- 완료 감지는 **LiveKit webhook + 서명 검증**(SDK webhook receiver). 검증 실패 → 401.
- `recordings.status` 값: `active` | `stopping` | `completed` | `failed`. `egress_id`는 유니크(webhook 매칭).
- 실시간 이벤트는 Phase 2와 동일한 camelCase JSON `{type, data}`: `recording.started` | `recording.ready`.
- presigned URL 만료는 1시간.
- 권한: 요청 `sender`는 인증 참가자(Phase 1/2 약한 신뢰 경계 계승; SSO는 후속). 녹화는 참가자 누구나.
- 비밀값(MinIO key/secret, LiveKit key/secret)은 환경변수로 주입. 하드코딩 금지.
- 커밋: Conventional Commits, 끝에 `Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>`.

## 기존 코드 컨텍스트 (Phase 1+2, master)

- `internal/config`: `Config{ LiveKitURL, LiveKitAPIKey, LiveKitAPISecret, HTTPAddr, DatabaseURL }`, `Load()` (ORDERED required-slice 검증).
- `internal/chat`: `Broadcaster` 인터페이스 `Broadcast(ctx, room string, payload []byte) error`, `NewLiveKitBroadcaster(url, key, secret)`. 이벤트 직렬화 패턴(`{type,data}` camelCase).
- `internal/db`: `Connect(ctx, url)(*pgxpool.Pool,error)`, `Migrate(url)error`(embed golang-migrate, pgx5 스킴), `New(DBTX)`, sqlc `Queries`. 마이그레이션은 `internal/db/migrations/`.
- `internal/api`: `NewRouter(a auth.Authenticator, rooms room.Service, iss *token.Issuer, logger *slog.Logger, chat chatService) http.Handler`. webhook 핸들러는 현재 로깅만(`webhook.go`).
- `internal/room`: `NewLiveKitService`, LiveKit `RoomServiceClient` 사용.
- `cmd/server/main.go`: config→migrate→pool→서비스→router 배선.
- `deploy/dev/docker-compose.yaml`: livekit(7880), redis, postgres(host 5434). `deploy/dev/.env.example`.
- `web/src`: `api.ts`(상대경로, `postJSON`/`requestJSON` 헬퍼), `chat.ts`(`applyEvent`), `ChatPanel.tsx`, `MeetingRoom.tsx`(room/identity props), `App.tsx`.

---

### Task 1: 인프라(Egress + MinIO) + MinIO 설정

docker-compose에 LiveKit Egress와 MinIO를 추가하고, 제어평면 설정에 MinIO 접속 정보를 더한다.

**Files:**
- Modify: `deploy/dev/docker-compose.yaml`
- Create: `deploy/dev/egress.yaml`
- Modify: `deploy/dev/.env.example`
- Modify: `control-plane/internal/config/config.go`
- Modify: `control-plane/internal/config/config_test.go`

**Interfaces:**
- Consumes: 기존 `config.Config`, `Load()`.
- Produces: `config.Config`에 `MinIOEndpoint, MinIOAccessKey, MinIOSecretKey, MinIOBucket string` 추가. 모두 필수(누락 시 에러). 로컬: endpoint `localhost:9000`, key/secret `minioadmin`/`minioadmin`, bucket `recordings`.

- [ ] **Step 1: Egress 설정 파일 작성**

`deploy/dev/egress.yaml`:

```yaml
redis:
  address: redis:6379
api_key: devkey
api_secret: devsecret-at-least-32-chars-long-xxxxx
ws_url: ws://livekit:7880
log_level: info
```

- [ ] **Step 2: docker-compose에 egress + minio 추가**

`deploy/dev/docker-compose.yaml`의 `services:`에 추가(기존 livekit/redis/postgres 유지):

```yaml
  minio:
    image: minio/minio:latest
    command: server /data --console-address ":9001"
    environment:
      MINIO_ROOT_USER: minioadmin
      MINIO_ROOT_PASSWORD: minioadmin
    ports:
      - "9000:9000"
      - "9001:9001"
    volumes:
      - minio-data:/data
  minio-init:
    image: minio/mc:latest
    depends_on:
      - minio
    entrypoint: >
      /bin/sh -c "
      until (mc alias set local http://minio:9000 minioadmin minioadmin) do sleep 1; done;
      mc mb -p local/recordings;
      exit 0;
      "
  egress:
    image: livekit/egress:latest
    environment:
      EGRESS_CONFIG_FILE: /etc/egress.yaml
    volumes:
      - ./egress.yaml:/etc/egress.yaml
    depends_on:
      - redis
      - livekit
    cap_add:
      - SYS_ADMIN

volumes:
  minio-data:
```

> 주의: egress 이미지는 헤드리스 Chrome으로 합성하므로 리소스를 많이 쓰고 일부 환경에서 `SYS_ADMIN` cap이나 충분한 `/dev/shm`이 필요하다. 로컬에서 egress가 뜨지 않으면 그 사실을 기록하고(이후 E2E에서 제약으로 명시) 나머지 작업을 진행한다.

`deploy/dev/.env.example`에 추가:

```
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin
MINIO_BUCKET=recordings
```

- [ ] **Step 3: config 실패 테스트 작성**

`config_test.go`의 happy-path 테스트들에 `MINIO_*` 환경변수를 set하고, 누락 케이스 추가:

```go
func TestLoad_MissingMinIOFails(t *testing.T) {
	t.Setenv("LIVEKIT_URL", "ws://localhost:7880")
	t.Setenv("LIVEKIT_API_KEY", "devkey")
	t.Setenv("LIVEKIT_API_SECRET", "secret-32-chars-xxxxxxxxxxxxxxxxx")
	t.Setenv("DATABASE_URL", "postgres://localhost/x")
	t.Setenv("MINIO_ENDPOINT", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for missing MINIO_ENDPOINT")
	}
}
```
기존 happy-path 테스트(`TestLoad_ReadsEnv` 등)에 `MINIO_ENDPOINT/ACCESS_KEY/SECRET_KEY/BUCKET`를 유효값으로 set해 깨지지 않게 한다.

- [ ] **Step 4: 테스트 실패 확인**

Run: `cd control-plane && go test ./internal/config/`
Expected: FAIL (MinIO 필드 미정의/검증 없음).

- [ ] **Step 5: config 구현**

`config.go`: `Config`에 `MinIOEndpoint, MinIOAccessKey, MinIOSecretKey, MinIOBucket string` 추가, `Load()`에서 `os.Getenv` 읽기, ORDERED required 슬라이스에 4개 추가(`MINIO_ENDPOINT`, `MINIO_ACCESS_KEY`, `MINIO_SECRET_KEY`, `MINIO_BUCKET`).

- [ ] **Step 6: 테스트 통과 + 인프라 기동 확인 후 커밋**

Run: `cd control-plane && go test ./internal/config/`
Expected: PASS.
Run: `cd deploy/dev && docker compose up -d minio minio-init && sleep 8 && docker compose exec -T minio mc --version 2>/dev/null; curl -fsS http://localhost:9000/minio/health/live && echo MINIO_OK`
Expected: `MINIO_OK`(MinIO 헬스). egress 기동은 best-effort(`docker compose up -d egress` 시도, 안 뜨면 보고에 기록).

```bash
git add deploy/dev/ control-plane/internal/config/
git commit -m "feat: Egress+MinIO 인프라와 MinIO 설정 추가"
```

---

### Task 2: recordings 마이그레이션 + sqlc 쿼리

`recordings` 테이블과 타입세이프 쿼리를 만든다.

**Files:**
- Create: `control-plane/internal/db/migrations/0002_recordings.up.sql`
- Create: `control-plane/internal/db/migrations/0002_recordings.down.sql`
- Modify: `control-plane/internal/db/queries.sql`
- Modify: (sqlc 재생성) `control-plane/internal/db/models.go`, `queries.sql.go`
- Test: `control-plane/internal/db/recordings_test.go`

**Interfaces:**
- Consumes: 기존 db 연결/마이그레이션.
- Produces: sqlc `Queries`에 메서드 추가:
  ```go
  CreateRecording(ctx, CreateRecordingParams{ID, RoomName, EgressID, StartedBy}) (Recording, error)  // status defaults 'active'
  GetRecordingByEgressID(ctx, egressID string) (Recording, error)
  ListRecordingsByRoom(ctx, roomName string) ([]Recording, error)  // started_at DESC
  GetRecording(ctx, id uuid) (Recording, error)
  SetRecordingStatus(ctx, SetRecordingStatusParams{ID, Status}) (Recording, error)
  CompleteRecording(ctx, CompleteRecordingParams{EgressID, Status, StorageKey, DurationSeconds, SizeBytes}) (Recording, error)
  CountActiveByRoom(ctx, roomName string) (int64, error)  // status='active' or 'stopping'
  ```

- [ ] **Step 1: 마이그레이션 SQL 작성**

`0002_recordings.up.sql`:

```sql
CREATE TABLE recordings (
    id               uuid PRIMARY KEY,
    room_name        text NOT NULL,
    egress_id        text NOT NULL UNIQUE,
    status           text NOT NULL DEFAULT 'active',
    storage_key      text,
    started_by       text NOT NULL,
    started_at       timestamptz NOT NULL DEFAULT now(),
    ended_at         timestamptz,
    duration_seconds integer,
    size_bytes       bigint
);
CREATE INDEX idx_recordings_room_started ON recordings (room_name, started_at);
```

`0002_recordings.down.sql`:

```sql
DROP TABLE IF EXISTS recordings;
```

- [ ] **Step 2: 쿼리 SQL 추가**

`queries.sql`에 추가(기존 message 쿼리 유지):

```sql
-- name: CreateRecording :one
INSERT INTO recordings (id, room_name, egress_id, started_by)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetRecordingByEgressID :one
SELECT * FROM recordings WHERE egress_id = $1;

-- name: GetRecording :one
SELECT * FROM recordings WHERE id = $1;

-- name: ListRecordingsByRoom :many
SELECT * FROM recordings WHERE room_name = $1 ORDER BY started_at DESC;

-- name: SetRecordingStatus :one
UPDATE recordings SET status = $2 WHERE id = $1 RETURNING *;

-- name: CompleteRecording :one
UPDATE recordings
SET status = $2, storage_key = $3, duration_seconds = $4, size_bytes = $5, ended_at = now()
WHERE egress_id = $1
RETURNING *;

-- name: CountActiveByRoom :one
SELECT count(*) FROM recordings WHERE room_name = $1 AND status IN ('active', 'stopping');
```

- [ ] **Step 3: 생성 + 통합 테스트 작성(실패 확인)**

Run: `cd control-plane && sqlc generate` (또는 `go run github.com/sqlc-dev/sqlc/cmd/sqlc@latest generate`).

`recordings_test.go` (테스트 postgres on 5434, `testURL`/`newQueries` 헬퍼는 기존 db_test.go 재사용):

```go
package db

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestRecordingLifecycle(t *testing.T) {
	q, done := newQueries(t)
	defer done()
	ctx := context.Background()

	r, err := q.CreateRecording(ctx, CreateRecordingParams{
		ID: uuid.New(), RoomName: "daily", EgressID: "eg_1", StartedBy: "alice",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if r.Status != "active" {
		t.Fatalf("want active, got %q", r.Status)
	}

	n, err := q.CountActiveByRoom(ctx, "daily")
	if err != nil || n != 1 {
		t.Fatalf("active count: %d err=%v", n, err)
	}

	got, err := q.GetRecordingByEgressID(ctx, "eg_1")
	if err != nil || got.ID != r.ID {
		t.Fatalf("get by egress: %+v err=%v", got, err)
	}

	done2, err := q.CompleteRecording(ctx, CompleteRecordingParams{
		EgressID: "eg_1", Status: "completed",
		StorageKey: pgText("daily/eg_1.mp4"), DurationSeconds: pgInt4(120), SizeBytes: pgInt8(999),
	})
	if err != nil || done2.Status != "completed" || !done2.StorageKey.Valid {
		t.Fatalf("complete: %+v err=%v", done2, err)
	}
}
```

> 주의: sqlc(pgx/v5)가 nullable `storage_key`/`duration_seconds`/`size_bytes`를 `pgtype.Text`/`pgtype.Int4`/`pgtype.Int8`로 생성한다. 위 `pgText`/`pgInt4`/`pgInt8`는 테스트 헬퍼로 작성하거나, 생성 타입에 맞춰 `CompleteRecordingParams` 필드 타입을 직접 구성한다. `go doc`으로 생성 타입을 확인하고 테스트를 맞춘다.

Run: `cd control-plane && TEST_DATABASE_URL="postgres://meeting:meeting@localhost:5434/meeting?sslmode=disable" go test ./internal/db/ -run TestRecording`
Expected: 처음엔 컴파일 실패(생성 타입 불일치) → Step 4에서 정렬.

- [ ] **Step 4: 생성 타입에 맞춰 정렬 후 통과**

`CompleteRecordingParams` 등 sqlc 생성 타입을 확인하고 테스트의 nullable 값 구성을 맞춘다. `go build ./...`.

Run: `cd control-plane && TEST_DATABASE_URL="postgres://meeting:meeting@localhost:5434/meeting?sslmode=disable" go test ./internal/db/`
Expected: PASS(기존 + recording).

- [ ] **Step 5: 커밋**

```bash
git add control-plane/internal/db/
git commit -m "feat: recordings 스키마와 sqlc 쿼리 추가"
```

---

### Task 3: MinIO presigned URL 스토리지 래핑

녹화 파일의 만료형 다운로드 URL을 발급하는 단위.

**Files:**
- Create: `control-plane/internal/storage/storage.go`
- Create: `control-plane/internal/storage/minio.go`
- Test: `control-plane/internal/storage/storage_test.go`

**Interfaces:**
- Consumes: `config`(MinIO endpoint/key/secret/bucket).
- Produces:
  ```go
  type PresignedURLProvider interface {
      PresignedGetURL(ctx context.Context, objectKey string, expiry time.Duration) (string, error)
  }
  func NewMinIOStorage(endpoint, accessKey, secretKey, bucket string, useSSL bool) (PresignedURLProvider, error)
  ```

- [ ] **Step 1: 인터페이스 + fake 계약 테스트**

`storage.go`:

```go
package storage

import (
	"context"
	"time"
)

// PresignedURLProvider issues time-limited download URLs for stored objects.
type PresignedURLProvider interface {
	PresignedGetURL(ctx context.Context, objectKey string, expiry time.Duration) (string, error)
}
```

`storage_test.go`:

```go
package storage

import (
	"context"
	"testing"
	"time"
)

type fakeStorage struct{ url string }

func (f *fakeStorage) PresignedGetURL(_ context.Context, _ string, _ time.Duration) (string, error) {
	return f.url, nil
}

func TestFakeStorage_SatisfiesInterface(t *testing.T) {
	var s PresignedURLProvider = &fakeStorage{url: "https://example/x"}
	got, err := s.PresignedGetURL(context.Background(), "k", time.Hour)
	if err != nil || got != "https://example/x" {
		t.Fatalf("got %q err=%v", got, err)
	}
}
```

- [ ] **Step 2: 테스트 동작 확인**

Run: `cd control-plane && go test ./internal/storage/`
Expected: PASS(인터페이스 + fake).

- [ ] **Step 3: MinIO 구현**

Run: `cd control-plane && go get github.com/minio/minio-go/v7`

`minio.go` — minio-go v7의 `minio.New`(credentials.NewStaticV4) + `PresignedGetObject`의 정확한 시그니처를 `go doc github.com/minio/minio-go/v7`로 확인하고 맞춘다:

```go
package storage

import (
	"context"
	"net/url"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type minioStorage struct {
	client *minio.Client
	bucket string
}

func NewMinIOStorage(endpoint, accessKey, secretKey, bucket string, useSSL bool) (PresignedURLProvider, error) {
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, err
	}
	return &minioStorage{client: client, bucket: bucket}, nil
}

func (s *minioStorage) PresignedGetURL(ctx context.Context, objectKey string, expiry time.Duration) (string, error) {
	u, err := s.client.PresignedGetObject(ctx, s.bucket, objectKey, expiry, url.Values{})
	if err != nil {
		return "", err
	}
	return u.String(), nil
}
```

- [ ] **Step 4: 빌드 확인**

Run: `cd control-plane && go build ./... && go vet ./internal/storage/`
Expected: 성공.

- [ ] **Step 5: 커밋**

```bash
git add control-plane/internal/storage/ control-plane/go.mod control-plane/go.sum
git commit -m "feat: MinIO presigned URL 스토리지 래핑 추가"
```

---

### Task 4: Egress 시작/중지 래핑

LiveKit Room Composite Egress를 시작/중지하는 단위. 인터페이스로 추상화.

**Files:**
- Create: `control-plane/internal/recording/egress.go`
- Create: `control-plane/internal/recording/egress_livekit.go`
- Test: `control-plane/internal/recording/egress_test.go`

**Interfaces:**
- Consumes: `config`(LiveKit URL/key/secret, MinIO 정보).
- Produces:
  ```go
  type EgressController interface {
      // StartRoomComposite starts recording a room to MinIO; returns the egress id.
      StartRoomComposite(ctx context.Context, room, objectKey string) (egressID string, err error)
      StopEgress(ctx context.Context, egressID string) error
  }
  func NewLiveKitEgress(url, apiKey, apiSecret string, minio MinIOOutput) EgressController
  type MinIOOutput struct{ Endpoint, AccessKey, SecretKey, Bucket string }
  ```

- [ ] **Step 1: 인터페이스 + fake 계약 테스트**

`egress.go`:

```go
package recording

import "context"

type EgressController interface {
	StartRoomComposite(ctx context.Context, room, objectKey string) (egressID string, err error)
	StopEgress(ctx context.Context, egressID string) error
}

type MinIOOutput struct {
	Endpoint, AccessKey, SecretKey, Bucket string
}
```

`egress_test.go`:

```go
package recording

import (
	"context"
	"testing"
)

type fakeEgress struct {
	started []string
	stopped []string
	id      string
}

func (f *fakeEgress) StartRoomComposite(_ context.Context, room, objectKey string) (string, error) {
	f.started = append(f.started, room+"|"+objectKey)
	if f.id == "" {
		f.id = "eg_fake"
	}
	return f.id, nil
}
func (f *fakeEgress) StopEgress(_ context.Context, egressID string) error {
	f.stopped = append(f.stopped, egressID)
	return nil
}

func TestFakeEgress_SatisfiesInterface(t *testing.T) {
	var e EgressController = &fakeEgress{}
	id, err := e.StartRoomComposite(context.Background(), "daily", "daily/x.mp4")
	if err != nil || id != "eg_fake" {
		t.Fatalf("start: id=%q err=%v", id, err)
	}
	if err := e.StopEgress(context.Background(), id); err != nil {
		t.Fatalf("stop: %v", err)
	}
}
```

- [ ] **Step 2: 테스트 동작 확인**

Run: `cd control-plane && go test ./internal/recording/`
Expected: PASS.

- [ ] **Step 3: LiveKit 구현**

`egress_livekit.go` — `lksdk.NewEgressClient`, `RoomCompositeEgressRequest`(RoomName, Layout, FileOutputs []*EncodedFileOutput{FileType MP4, Filepath, Output S3Upload}), `StartRoomCompositeEgress`, `StopEgress`의 정확한 타입/필드를 `go doc github.com/livekit/protocol/livekit`(Egress 관련)와 `go doc github.com/livekit/server-sdk-go/v2.EgressClient`로 확인하고 맞춘다:

```go
package recording

import (
	"context"

	lksdk "github.com/livekit/server-sdk-go/v2"
	"github.com/livekit/protocol/livekit"
)

type liveKitEgress struct {
	client *lksdk.EgressClient
	minio  MinIOOutput
}

func NewLiveKitEgress(url, apiKey, apiSecret string, minio MinIOOutput) EgressController {
	return &liveKitEgress{
		client: lksdk.NewEgressClient(url, apiKey, apiSecret),
		minio:  minio,
	}
}

func (e *liveKitEgress) StartRoomComposite(ctx context.Context, room, objectKey string) (string, error) {
	req := &livekit.RoomCompositeEgressRequest{
		RoomName: room,
		Layout:   "grid",
		FileOutputs: []*livekit.EncodedFileOutput{{
			FileType: livekit.EncodedFileType_MP4,
			Filepath: objectKey,
			Output: &livekit.EncodedFileOutput_S3{S3: &livekit.S3Upload{
				Endpoint:  e.minio.Endpoint,
				AccessKey: e.minio.AccessKey,
				Secret:    e.minio.SecretKey,
				Bucket:    e.minio.Bucket,
				ForcePathStyle: true,
			}},
		}},
	}
	info, err := e.client.StartRoomCompositeEgress(ctx, req)
	if err != nil {
		return "", err
	}
	return info.EgressId, nil
}

func (e *liveKitEgress) StopEgress(ctx context.Context, egressID string) error {
	_, err := e.client.StopEgress(ctx, &livekit.StopEgressRequest{EgressId: egressID})
	return err
}
```

> 주의: `S3Upload` 필드명(`Endpoint`/`Secret`/`ForcePathStyle`), `EncodedFileOutput`의 oneof output 래퍼 타입, `RoomCompositeEgressRequest`의 출력 필드(`FileOutputs` vs 단수 `Output`/`File`)는 protocol 버전에 따라 다르다. `go doc`으로 설치된 v1.46.0의 정확한 타입을 확인하고 맞춘다. MinIO는 path-style 접근이 필요하므로 `ForcePathStyle: true`(또는 해당 버전의 동등 필드)를 설정한다.

- [ ] **Step 4: 빌드 확인**

Run: `cd control-plane && go build ./... && go vet ./internal/recording/`
Expected: 성공.

- [ ] **Step 5: 커밋**

```bash
git add control-plane/internal/recording/
git commit -m "feat: LiveKit Room Composite Egress 시작/중지 래핑 추가"
```

---

### Task 5: recording 서비스 (상태 전이 + 중복 방지 + broadcast)

Egress·DB·broadcaster·storage를 묶는 서비스.

**Files:**
- Create: `control-plane/internal/recording/service.go`
- Create: `control-plane/internal/recording/events.go`
- Test: `control-plane/internal/recording/service_test.go`

**Interfaces:**
- Consumes: `EgressController`(Task 4), `chat.Broadcaster`(Phase 2), `storage.PresignedURLProvider`(Task 3), db `Querier`(Task 2 메서드 부분집합).
- Produces:
  ```go
  type RecordingDTO struct {
      ID, Room, Status, StartedBy string
      StartedAt time.Time
      EndedAt   *time.Time
      DurationSeconds *int32
  }
  var ErrAlreadyRecording = errors.New("a recording is already active")
  var ErrNotCompleted     = errors.New("recording not completed")
  type Service struct { /* querier, egress, broadcaster, storage, bucket */ }
  func NewService(q Querier, egress EgressController, b chat.Broadcaster, store storage.PresignedURLProvider) *Service
  func (s *Service) Start(ctx, room, sender string) (RecordingDTO, error)   // ErrAlreadyRecording if active exists
  func (s *Service) Stop(ctx, room string) error                            // stops active egress; 404-able if none
  func (s *Service) List(ctx, room string) ([]RecordingDTO, error)
  func (s *Service) PlaybackURL(ctx, id string) (string, error)             // ErrNotCompleted if not completed
  func (s *Service) HandleEgressEnded(ctx, egressID, storageKey string, durationSec int, sizeBytes int64, ok bool) error  // webhook → complete/failed
  ```
  `Querier`는 recording 메서드 부분집합 인터페이스(`*db.Queries`가 만족, 컴파일 어설션).

- [ ] **Step 1: 이벤트 + 실패 테스트 작성**

`events.go` (Phase 2 패턴): `recording.started`/`recording.ready` 타입과 `marshalEvent` (chat의 것과 동일 형태 — 별도 헬퍼로 둠).

`service_test.go` (fake Querier + fakeEgress + fakeBroadcaster + fakeStorage):

```go
func TestStart_CreatesEgressAndBroadcasts(t *testing.T) {
	q := newFakeQuerier()
	eg := &fakeEgress{}
	b := &fakeBroadcaster{}
	st := &fakeStorage{url: "https://x/playback"}
	s := NewService(q, eg, b, st)

	dto, err := s.Start(context.Background(), "daily", "alice")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if dto.Status != "active" || dto.Room != "daily" {
		t.Fatalf("unexpected dto: %+v", dto)
	}
	if len(eg.started) != 1 {
		t.Fatalf("egress not started")
	}
	if len(b.calls) != 1 {
		t.Fatalf("expected recording.started broadcast")
	}
}

func TestStart_RejectsDuplicate(t *testing.T) {
	q := newFakeQuerier()
	q.activeCount = 1 // simulate existing active recording
	s := NewService(q, &fakeEgress{}, &fakeBroadcaster{}, &fakeStorage{})
	if _, err := s.Start(context.Background(), "daily", "alice"); err != ErrAlreadyRecording {
		t.Fatalf("expected ErrAlreadyRecording, got %v", err)
	}
}

func TestHandleEgressEnded_Completes(t *testing.T) {
	q := newFakeQuerier()
	q.seedActive("eg_1", "daily")
	s := NewService(q, &fakeEgress{}, &fakeBroadcaster{}, &fakeStorage{})
	if err := s.HandleEgressEnded(context.Background(), "eg_1", "daily/eg_1.mp4", 120, 999, true); err != nil {
		t.Fatalf("handle: %v", err)
	}
	if q.byEgress["eg_1"].status != "completed" {
		t.Fatalf("expected completed, got %q", q.byEgress["eg_1"].status)
	}
}

func TestPlaybackURL_RequiresCompleted(t *testing.T) {
	q := newFakeQuerier()
	id := q.seedActive("eg_2", "daily") // active, not completed
	s := NewService(q, &fakeEgress{}, &fakeBroadcaster{}, &fakeStorage{url: "https://x"})
	if _, err := s.PlaybackURL(context.Background(), id); err != ErrNotCompleted {
		t.Fatalf("expected ErrNotCompleted, got %v", err)
	}
}
```

`newFakeQuerier`는 recording `Querier` 인터페이스를 만족하는 인메모리 fake(테스트 파일 내; `activeCount`, `seedActive`, `byEgress` 등 테스트 보조 포함).

- [ ] **Step 2: 테스트 실패 확인**

Run: `cd control-plane && go test ./internal/recording/`
Expected: 컴파일 실패(`NewService`/`Service`/`ErrAlreadyRecording` 등 미정의).

- [ ] **Step 3: service.go 구현**

`Querier` 인터페이스(서비스가 쓰는 db 메서드: `CountActiveByRoom`, `CreateRecording`, `ListRecordingsByRoom`, `GetRecording`, `GetRecordingByEgressID`, `SetRecordingStatus`, `CompleteRecording`), `RecordingDTO`, 에러 sentinel, `NewService`, `Start`/`Stop`/`List`/`PlaybackURL`/`HandleEgressEnded` 구현.
- `Start`: `CountActiveByRoom>0`이면 `ErrAlreadyRecording`. egress object key 생성(`room/<uuid>.mp4`) → `egress.StartRoomComposite` → `CreateRecording(egressID)` → `recording.started` broadcast → DTO. (egress 시작 실패면 행 미생성, 에러 반환. broadcast 실패는 DB-first 로깅.)
- `Stop`: 룸의 active recording 조회 → 없으면 식별 가능한 not-found 에러 → `egress.StopEgress` → `SetRecordingStatus(stopping)`.
- `List`: `ListRecordingsByRoom` → DTO 슬라이스.
- `PlaybackURL`: `GetRecording(id)` → status != completed면 `ErrNotCompleted` → `storage.PresignedGetURL(storage_key, 1h)`.
- `HandleEgressEnded`: `CompleteRecording(egressID, completed/failed, ...)` → `recording.ready` broadcast(성공 시). `ok=false`면 status=`failed`.
- 컴파일 어설션 `var _ Querier = (*db.Queries)(nil)`.

- [ ] **Step 4: 테스트 통과 확인**

Run: `cd control-plane && go test ./internal/recording/`
Expected: PASS.

- [ ] **Step 5: 커밋**

```bash
git add control-plane/internal/recording/
git commit -m "feat: recording 서비스(시작/중지/목록/재생/완료처리) 추가"
```

---

### Task 6: recording HTTP API 라우트

**Files:**
- Create: `control-plane/internal/api/recording.go`
- Modify: `control-plane/internal/api/api.go` (NewRouter에 recording 서비스 주입 + 라우트)
- Modify: `control-plane/internal/api/api_test.go` (newTestRouter 갱신)
- Test: `control-plane/internal/api/recording_test.go`

**Interfaces:**
- Consumes: `recording.Service`(메서드 부분집합 `recordingService` 인터페이스).
- Produces: `NewRouter`에 `rec recordingService` 6번째 인자 추가. 라우트:
  - `POST /api/rooms/{room}/recording/start` `{sender}` → 201 | 409(ErrAlreadyRecording)
  - `POST /api/rooms/{room}/recording/stop` `{sender}` → 200 | 404
  - `GET /api/rooms/{room}/recordings` → 200 배열
  - `GET /api/recordings/{id}/playback` → 200 `{url}` | 409(ErrNotCompleted)

- [ ] **Step 1: recordingService 인터페이스 + 실패 테스트**

`recording.go` 상단 인터페이스:

```go
type recordingService interface {
	Start(ctx context.Context, room, sender string) (recording.RecordingDTO, error)
	Stop(ctx context.Context, room string) error
	List(ctx context.Context, room string) ([]recording.RecordingDTO, error)
	PlaybackURL(ctx context.Context, id string) (string, error)
}
```

`recording_test.go`: fake recordingService로 라우트 상태코드 테스트(start 201, 중복 409, stop 200/404, playback 200/409).

- [ ] **Step 2: newTestRouter 갱신 + 실패 확인**

`api_test.go`의 `newTestRouter()`를 6-arg로 갱신(`&fakeRecording{}` 추가). 다른 fake들과 동일 패턴.

Run: `cd control-plane && go test ./internal/api/`
Expected: 컴파일 실패(NewRouter arity, 라우트 없음).

- [ ] **Step 3: 핸들러 + 라우트 구현**

`recording.go` 핸들러(JSON 디코드 → 서비스 → 상태코드; `errors.Is(err, recording.ErrAlreadyRecording)`→409, `recording.ErrNotCompleted`→409, not-found→404, decode 실패→400). `api.go`의 `NewRouter`에 `rec recordingService` 추가 + 라우트 등록.

- [ ] **Step 4: 테스트 통과 확인**

Run: `cd control-plane && go test ./internal/api/`
Expected: PASS(기존 + recording).

- [ ] **Step 5: 커밋**

```bash
git add control-plane/internal/api/
git commit -m "feat: recording HTTP API 라우트 추가"
```

---

### Task 7: webhook 업그레이드 (서명 검증 + egress 이벤트)

Phase 1의 로깅-only webhook을 서명 검증 + egress 이벤트 처리로 업그레이드.

**Files:**
- Modify: `control-plane/internal/api/webhook.go`
- Modify: `control-plane/internal/api/api.go` (webhook 핸들러에 receiver + recording 서비스 주입)
- Test: `control-plane/internal/api/webhook_test.go`

**Interfaces:**
- Consumes: LiveKit webhook receiver(SDK), `recordingService`에 `HandleEgressEnded` 추가.
- Produces: `/webhook/livekit`가 서명 검증 후 egress 이벤트를 처리. `recordingService` 인터페이스에 `HandleEgressEnded(ctx, egressID, storageKey string, durationSec int, sizeBytes int64, ok bool) error` 추가.
- **`NewRouter` 시그니처 변경(이 task에서 확정)**: webhook receiver가 LiveKit key/secret을 필요로 하므로 `NewRouter(a auth.Authenticator, rooms room.Service, iss *token.Issuer, logger *slog.Logger, chat chatService, rec recordingService, webhookAPIKey, webhookAPISecret string) http.Handler`. (Task 6에서 `rec`까지 7개 인자였고, 여기서 webhook key/secret 2개를 추가해 9개가 된다.) `newTestRouter()`도 더미 key/secret(`"devkey"`, `"devsecret-at-least-32-chars-long-xxxxx"`)을 넘기도록 갱신한다. main.go는 `cfg.LiveKitAPIKey`/`cfg.LiveKitAPISecret`를 넘긴다.

- [ ] **Step 1: 실패 테스트 작성**

`webhook_test.go`에 추가/수정:
- 유효 서명 + `egress_ended`(성공) → 200 + recordingService.HandleEgressEnded 호출됨(fake로 확인).
- 위조/누락 서명 → 401.

LiveKit webhook 서명: `auth.NewAccessToken`로 페이로드 해시를 담은 JWT를 Authorization 헤더에. 테스트는 SDK의 `webhook.NewReceiver`(또는 `auth`)가 검증할 수 있는 유효 토큰을 생성해 첨부. 정확한 검증 API는 `go doc github.com/livekit/protocol/webhook` 또는 `auth`로 확인.

```go
func TestWebhook_RejectsBadSignature(t *testing.T) {
	h := newTestRouter()
	req := httptest.NewRequest("POST", "/webhook/livekit", strings.NewReader(`{"event":"egress_ended"}`))
	req.Header.Set("Authorization", "bogus")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", rec.Code)
	}
}
```
(유효-서명 테스트는 SDK로 올바른 토큰을 만들어 첨부하고 200 + HandleEgressEnded 호출을 fake로 검증. 정확한 토큰 생성/검증 API는 설치된 SDK로 확인해 맞춘다.)

- [ ] **Step 2: 테스트 실패 확인**

Run: `cd control-plane && go test ./internal/api/ -run Webhook`
Expected: FAIL(서명 검증 없음 → bogus가 401 아님).

- [ ] **Step 3: webhook 업그레이드 구현**

`webhook.go`: LiveKit webhook receiver로 Authorization 헤더 검증(API key/secret). 검증 실패 → 401. 성공 시 `WebhookEvent` 파싱:
- `event == "egress_ended"`: `EgressInfo`에서 egress_id, 파일 정보(storage key/object, 길이, 크기), 상태(완료/실패)를 추출 → `rec.HandleEgressEnded(...)`.
- `egress_started`/`egress_updated`: status 전이(active/유지) — 최소 처리 또는 로깅.
- room 이벤트: 1단계대로 로깅만.

`api.go`: `NewRouter`가 webhook 핸들러에 receiver(key/secret로 생성)와 recording 서비스를 전달하도록 배선(이미 `rec`, logger가 주입됨; receiver는 NewRouter 내부에서 key/secret으로 생성하거나 인자로). webhook 핸들러가 egress 정보를 추출하려면 `recordingService`에 `HandleEgressEnded`가 있어야 하므로 인터페이스에 추가하고 fake도 갱신.

> 주의: webhook 검증 API(`webhook.NewReceiver(apiKey, apiSecret)` + `Receive(body, authHeader)`), `WebhookEvent` 구조(`.Event`, `.EgressInfo`, `EgressInfo.FileResults`/`File`의 location/duration/size 필드)는 protocol 버전에 따라 다르다. `go doc github.com/livekit/protocol/webhook`와 `go doc github.com/livekit/protocol/livekit.EgressInfo`로 확인하고 맞춘다. webhook은 원본 body가 필요하므로 `io.ReadAll`로 읽어 receiver에 전달한다.

- [ ] **Step 4: 테스트 통과 확인**

Run: `cd control-plane && go test ./internal/api/`
Expected: PASS(서명 401 + 유효 egress_ended 처리).

- [ ] **Step 5: 커밋**

```bash
git add control-plane/internal/api/
git commit -m "feat: webhook 서명 검증 + egress 이벤트 처리 추가"
```

---

### Task 8: main 배선

storage·egress·recording 서비스를 조립하고 NewRouter에 주입.

**Files:**
- Modify: `control-plane/cmd/server/main.go`

**Interfaces:**
- Consumes: 모든 internal 패키지.
- Produces: 기동 시 storage(MinIO)·egress(LiveKit)·recording 서비스 생성 → `api.NewRouter(a, rooms, iss, logger, chatSvc, recSvc)`.

- [ ] **Step 1: main 갱신**

`main.go`에 config 로드 이후 추가:

```go
store, err := storage.NewMinIOStorage(cfg.MinIOEndpoint, cfg.MinIOAccessKey, cfg.MinIOSecretKey, cfg.MinIOBucket, false)
if err != nil {
	logger.Error("minio", "err", err)
	os.Exit(1)
}
egress := recording.NewLiveKitEgress(cfg.LiveKitURL, cfg.LiveKitAPIKey, cfg.LiveKitAPISecret,
	recording.MinIOOutput{Endpoint: cfg.MinIOEndpoint, AccessKey: cfg.MinIOAccessKey, SecretKey: cfg.MinIOSecretKey, Bucket: cfg.MinIOBucket})
recSvc := recording.NewService(queries, egress, broadcaster, store)

handler := api.NewRouter(a, rooms, iss, logger, chatSvc, recSvc, cfg.LiveKitAPIKey, cfg.LiveKitAPISecret)
```

(`queries`/`broadcaster`는 이미 Phase 2에서 생성됨. recording 서비스도 같은 `queries`를 쓴다 — `*db.Queries`가 recording `Querier`도 만족. NewRouter의 마지막 두 인자는 Task 7에서 추가된 webhook 서명 검증용 LiveKit key/secret이다.)

> 참고: Task 6에서 `NewRouter`에 `rec`가 추가되는 순간 main.go가 컴파일되려면 recSvc 생성(storage+egress+recording.NewService)이 필요하다. Task 3/4/5가 이미 그 생성자들을 제공하므로, Task 6 구현자가 main.go에 recSvc 배선을 함께 넣어 컴파일을 맞춘다(Phase 2에서 API task가 main을 선배선한 것과 동일 패턴). 이 Task 8은 그 배선이 완전한지(storage/egress/recSvc 생성, webhook key/secret 전달) 검증·완성한다.

- [ ] **Step 2: 빌드 + vet 확인**

Run: `cd control-plane && go build ./... && go vet ./...`
Expected: 성공.

- [ ] **Step 3: 서버 기동 스모크 (recording start API)**

Run (livekit + redis + postgres + minio 기동 상태; egress는 떠 있으면 더 좋지만 start API 자체는 egress 큐잉이라 응답 받음):
```bash
cd control-plane
set -a; source ../deploy/dev/.env; set +a
AUTH_USERS="alice:wonderland" go run ./cmd/server &
sleep 4
curl -sS -o /dev/null -w '%{http_code}\n' -XPOST localhost:8080/api/rooms/daily/recording/start -H 'content-type: application/json' -d '{"sender":"alice"}'
curl -fsS localhost:8080/api/rooms/daily/recordings
# kill the go run process
```
Expected: start가 201(egress 서비스가 없으면 LiveKit이 egress를 큐에 넣고 id 반환 — 환경에 따라 에러일 수 있으니, egress 미기동 시 5xx가 나오면 보고에 환경 제약으로 기록). recordings 목록에 행 표시(start가 성공한 경우).

- [ ] **Step 4: 커밋**

```bash
git add control-plane/cmd/server/main.go
git commit -m "feat: 서버에 storage·egress·recording 서비스 배선"
```

---

### Task 9: 프론트 — 녹화 API + 버튼/인디케이터 + 다시보기

**Files:**
- Modify: `web/src/api.ts`
- Modify: `web/src/chat.ts` (recording 이벤트 타입 추가 — 또는 별도 `recording.ts`)
- Create: `web/src/RecordingControls.tsx`
- Modify: `web/src/MeetingRoom.tsx`
- Test: `web/src/recording.test.ts`

**Interfaces:**
- Consumes: 제어평면 recording API, 데이터 채널 이벤트(`recording.started`/`recording.ready`).
- Produces:
  ```ts
  // api.ts
  export async function startRecording(room: string, sender: string): Promise<Recording>
  export async function stopRecording(room: string, sender: string): Promise<void>
  export async function listRecordings(room: string): Promise<Recording[]>
  export async function getPlaybackURL(id: string): Promise<string>
  export type Recording = { id, room, status, startedBy, startedAt, endedAt?, durationSeconds? }
  ```
  녹화 상태 reducer: `recording.started`→활성 표시, `recording.ready`→목록 갱신 트리거.

- [ ] **Step 1: recording 이벤트/타입 + 실패 테스트**

`recording.test.ts`: 데이터 채널 이벤트를 접는 작은 reducer(또는 chat.ts의 applyEvent 확장)가 `recording.started`로 `isRecording=true`, `recording.ready`로 새 녹화 id를 노출하는지 테스트. (순수 함수 단위 테스트.)

- [ ] **Step 2: 테스트 실패 확인**

Run: `cd web && npm test`
Expected: FAIL(미구현).

- [ ] **Step 3: api.ts + 이벤트 처리 구현**

`api.ts`에 recording 메서드 추가(상대경로). recording 이벤트 처리 로직(별도 `recording.ts` 또는 chat reducer 확장) 구현 — `recording.started`/`recording.ready` 분기. 테스트 GREEN.

- [ ] **Step 4: RecordingControls + MeetingRoom 통합**

`RecordingControls.tsx`: props `{ room, identity }`. 녹화 시작/중지 버튼(`startRecording`/`stopRecording`), 데이터 채널로 받은 녹화 상태로 "● 녹화 중" 인디케이터, 다시보기 목록(`listRecordings`) + 각 항목 재생(`getPlaybackURL`로 받은 URL을 `<video>` src 또는 새 탭). `MeetingRoom.tsx`의 `<LiveKitRoom>` 내부에 배치(데이터 채널 컨텍스트 필요), room/identity 전달.

> 주의: `useDataChannel` 수신 핸들러는 chat 이벤트와 recording 이벤트를 함께 받으므로(같은 데이터 채널), payload의 `type`으로 분기한다. ChatPanel과 RecordingControls가 같은 데이터 채널을 구독해도 무방하나, 각자 자기 `type`만 처리한다.

- [ ] **Step 5: 빌드 + 테스트 + 커밋**

Run: `cd web && npm test && npm run build`
Expected: 통과.

```bash
git add web/src/
git commit -m "feat: 프론트 녹화 컨트롤·인디케이터·다시보기 추가"
```

---

### Task 10: K8s Egress + MinIO 매니페스트

**Files:**
- Create: `deploy/k8s/egress.yaml`
- Create: `deploy/k8s/minio.yaml`
- Modify: `deploy/k8s/control-plane.yaml` (MINIO_* env)
- Modify: `deploy/k8s/README.md`

**Interfaces:**
- Produces: egress Deployment(+ ConfigMap egress.yaml), MinIO StatefulSet + Service + Secret, control-plane Secret에 MINIO_* 추가. README에 운영 주의(egress 리소스, MinIO→관리형 S3 대안).

- [ ] **Step 1: egress + minio 매니페스트 작성**

`deploy/k8s/egress.yaml`: egress `Deployment`(livekit/egress 이미지, `EGRESS_CONFIG_FILE` from ConfigMap, redis/ws_url 설정) + `ConfigMap`(egress.yaml). egress는 `SYS_ADMIN`/shm 요구를 securityContext/volume(`/dev/shm` emptyDir Memory)로 반영.
`deploy/k8s/minio.yaml`: MinIO `StatefulSet`(minio/minio, PVC `/data`, PGDATA식 footgun 없음) + `Service`(9000) + `Secret`(MINIO_ROOT_USER/PASSWORD). bucket 생성은 Job 또는 README 수동 절차.

- [ ] **Step 2: control-plane MINIO env 추가**

`control-plane.yaml`의 `control-plane-secrets`에 `MINIO_ENDPOINT: minio:9000`, `MINIO_ACCESS_KEY`/`MINIO_SECRET_KEY`(minioadmin), `MINIO_BUCKET: recordings` 추가.

- [ ] **Step 3: 검증**

Run: `cd /Users/nathan/workspace/my_app/super-meeting && kubeconform -strict deploy/k8s/egress.yaml deploy/k8s/minio.yaml deploy/k8s/control-plane.yaml`
Expected: 통과.

- [ ] **Step 4: 커밋**

```bash
git add deploy/k8s/
git commit -m "feat: K8s Egress·MinIO 매니페스트와 MINIO_* 추가"
```

---

### Task 11: E2E 통합 검증

**Files:**
- Create: `docs/superpowers/verification/2026-06-23-recording-e2e.md`

**Interfaces:**
- Consumes: 전체 스택(livekit, egress, minio, postgres, 제어평면, 프론트).
- Produces: 검증 절차서 + 실제 결과(자동 가능 범위 + 수동/제약 정직히 기록).

- [ ] **Step 1: 전체 스택 기동**

Run: `cd deploy/dev && docker compose up -d` (livekit, redis, postgres, minio, minio-init, egress). egress가 로컬에서 안 뜨면 그 사실을 기록.

- [ ] **Step 2: recording API 스모크 + 상태 전이**

제어평면 기동 후(실제 출력 캡처):
- `POST /api/rooms/daily/recording/start {sender:alice}` → 201 + recording(status active, egress_id).
- 중복 `start` → 409.
- `GET /api/rooms/daily/recordings` → active 행.
- `POST /api/rooms/daily/recording/stop {sender:alice}` → 200.
- DB 확인: `docker compose exec -T postgres psql -U meeting -c "select id,status,egress_id from recordings;"`.

- [ ] **Step 3: webhook → 완료 전이 (egress 실제 동작 시) 또는 시뮬레이션**

egress가 실제로 동작하면: 녹화 중지 후 LiveKit이 `egress_ended` webhook 전송 → recordings status `completed` + storage_key 기록 → MinIO에 mp4 존재(`docker compose exec -T minio mc ls local/recordings` 또는 콘솔) → `GET /api/recordings/{id}/playback`가 presigned URL 반환.
egress가 로컬에서 동작하지 않으면: webhook 처리 경로를 **서명된 합성 egress_ended payload**를 제어평면에 직접 POST해 검증(서명 검증 + completed 전이 + DB 반영)하고, 이를 시뮬레이션으로 명시.

- [ ] **Step 4: webhook 서명 거부 확인**

Run: 잘못된 Authorization으로 `/webhook/livekit` POST → 401 캡처.

- [ ] **Step 5: 프론트 빌드/테스트 + 검증 문서화 + 커밋**

Run: `cd web && npm test && npm run build`
`docs/superpowers/verification/2026-06-23-recording-e2e.md`에 절차·실제 출력·통과/수동/제약(egress 로컬 동작 여부, K8s 미적용)을 정직히 기록. 시작한 프로세스 정리, compose 스택 유지.

```bash
git add docs/superpowers/verification/
git commit -m "docs: 녹화 E2E 검증 절차와 결과 기록"
```

---

## 완료 기준 (Phase 3)

- 인증 참가자가 회의 중 녹화를 시작/중지할 수 있고, 룸 전체에 "● 녹화 중"이 표시된다.
- 녹화가 완료되면(또는 서명된 egress_ended webhook 처리 시) recordings가 `completed`로 전이되고 storage_key가 기록된다.
- 다시보기 목록을 조회하고 completed 녹화의 presigned URL로 재생할 수 있다.
- webhook은 서명 검증을 통과한 요청만 처리한다(위조는 401).
- 중복 녹화 시작은 409로 거부된다.
- 모든 Go 단위/통합 테스트와 프론트 단위 테스트가 통과한다.

## 범위 밖 (후속)

- 자동 녹화, 호스트 전용 권한/역할 모델, track별 녹화, 녹화 편집/트림
- 자막/요약 연동(Phase 4)
- room 이벤트 webhook 영속화(participant 등 — 현재 로깅만)
