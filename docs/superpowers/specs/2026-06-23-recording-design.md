# Phase 3 설계: 녹화/다시보기

작성일: 2026-06-23
선행: [Phase 1 코어 회의](2026-06-23-video-conferencing-design.md) + [Phase 2 채팅](2026-06-23-chat-design.md) 완료(master)

## 1. 개요

회의를 녹화하고 나중에 다시 볼 수 있게 한다. 인증된 참가자가 회의 중 수동으로
녹화를 시작/중지하면, LiveKit Egress가 룸 전체를 하나의 합성 영상(mp4)으로
오브젝트 스토리지(MinIO)에 저장한다. 녹화 완료는 LiveKit webhook(서명 검증)으로
감지해 메타데이터를 PostgreSQL에 기록하고, 다시보기는 만료형 presigned URL로 제공한다.

이 단계에서 Phase 1/2 동안 미뤘던 **webhook 서명 검증 + 이벤트 영속화**도 함께
완성한다(egress 완료 감지가 webhook을 요구하므로 자연스럽게 묶인다).

## 2. 요구사항

| 항목 | 결정 |
|---|---|
| 녹화 대상 | Room Composite(룸 전체 합성 단일 mp4) |
| 트리거 | 수동 시작/중지 |
| 권한 | 인증된 참가자 누구나 시작/중지 + 녹화 상태를 룸 전체에 표시 |
| 저장소 | MinIO(S3 호환). Egress가 직접 업로드 |
| 완료 감지 | LiveKit webhook(egress 이벤트) + 서명 검증 |
| 다시보기 | 녹화 목록 + presigned URL 재생 |
| 메타데이터 | PostgreSQL(Phase 2에서 도입한 DB 재사용) |

스코프 경계(이 스펙 밖, 후속):
- 자동 녹화(회의 시작 시), 호스트 전용 권한/역할 모델
- track별 개별 녹화, 녹화 편집/트림
- 자막/요약 연동(Phase 4)

## 3. 아키텍처 / 데이터 흐름

```
  브라우저(React)
   │ ① 시작: POST /api/rooms/{room}/recording/start {sender}
   ▼
  제어평면(Go) ── ② StartRoomCompositeEgress(MinIO 출력) ──▶ LiveKit
   │                                                          │
   │ ③ recordings 행 생성(status=active, egress_id)            │ Egress 서비스가
   │ ④ broadcast "recording.started" (데이터채널)              │ 룸을 합성 → MinIO 업로드
   ▼                                                          ▼
  PostgreSQL(recordings)                                   MinIO(mp4)
                                                              │
   중지: POST .../recording/stop → StopEgress → status=stopping │
                                                              │ ⑤ 완료 시
  LiveKit ── egress_ended webhook (서명) ──▶ 제어평면 ──────────┘
   │                                          │ ⑥ 서명 검증 후 recordings 갱신
   │                                          │   (status=completed, storage_key, duration, size)
   │                                          │ ⑦ broadcast "recording.ready"
   ▼
  다시보기: GET /api/rooms/{room}/recordings (목록)
            GET /api/recordings/{id}/playback → MinIO presigned URL(만료)
```

핵심: Egress는 **비동기**다. 시작 API는 egress를 트리거하고 즉시 반환하며, 실제
파일 저장 완료는 webhook으로 확정된다. 메타데이터의 진실 소스는 제어평면 +
PostgreSQL이고, webhook이 상태 전이를 구동한다.

## 4. 인프라 추가 (Phase 3의 핵심 변화)

- **LiveKit Egress 서비스**: Egress는 LiveKit 서버와 별개의 서비스(컨테이너)다.
  docker-compose와 K8s에 `egress` 서비스를 추가하고 Redis로 LiveKit과 통신한다.
  Egress는 헤드리스 Chrome으로 룸을 렌더링해 합성하므로 리소스(CPU/메모리)를 더 쓴다.
- **MinIO**: docker-compose + K8s에 S3 호환 오브젝트 스토리지로 추가. Egress가 녹화
  파일을 직접 업로드하고, 제어평면은 presigned URL 발급을 위해 접근한다.
- 환경변수 추가: MinIO endpoint/access key/secret/bucket, Egress 설정.

## 5. 데이터 모델 (PostgreSQL, 신규)

### `recordings`
| 컬럼 | 타입 | 설명 |
|---|---|---|
| `id` | uuid (PK) | 녹화 식별자 |
| `room_name` | text | 회의방(인덱스) |
| `egress_id` | text | LiveKit egress 식별자(webhook 매칭용, 유니크) |
| `status` | text | `active` / `stopping` / `completed` / `failed` |
| `storage_key` | text null | MinIO 오브젝트 키(완료 시) |
| `started_by` | text | 시작한 참가자 identity |
| `started_at` | timestamptz | 시작 시각 |
| `ended_at` | timestamptz null | 종료 시각 |
| `duration_seconds` | int null | 길이(완료 시) |
| `size_bytes` | bigint null | 파일 크기(완료 시) |

인덱스: `(room_name, started_at)` 목록 조회용, `egress_id` 유니크(webhook 매칭).

## 6. API 표면 (제어평면)

| 메서드 | 경로 | 바디 | 동작 |
|---|---|---|---|
| POST | `/api/rooms/{room}/recording/start` | `{sender}` | Egress 시작 + recordings 행 생성 → 201. 룸에 active 녹화가 있으면 409 |
| POST | `/api/rooms/{room}/recording/stop` | `{sender}` | 해당 룸 active egress 중지 → 200 (없으면 404) |
| GET | `/api/rooms/{room}/recordings` | — | 룸의 녹화 목록(상태 포함) |
| GET | `/api/recordings/{id}/playback` | — | completed 녹화의 presigned URL(만료) 반환. 미완료면 409 |

권한: Phase 1/2와 동일하게 요청의 `sender`는 인증된 참가자라는 약한 신뢰 경계
(SSO 도입 시 토큰 기반으로 강화 — Phase 1/2 결정 계승). 녹화는 참가자 누구나 가능.

## 7. webhook 업그레이드 (서명 검증 + egress 이벤트 영속화)

Phase 1의 로깅-only `/webhook/livekit`를 다음으로 업그레이드한다:
- **서명 검증**: LiveKit SDK의 WebhookReceiver로 Authorization 헤더(JWT)를 API
  key/secret으로 검증. 검증 실패 시 401.
- **egress 이벤트 처리**: `egress_started`/`egress_updated`/`egress_ended` 이벤트에서
  `egress_id`로 `recordings` 행을 찾아 상태를 전이한다. `egress_ended`가 성공이면
  `completed`(storage_key/duration/size 기록), 실패면 `failed`.
- room 이벤트(participant 등)도 같은 엔드포인트로 오므로 이벤트 타입으로 분기한다
  (room 이벤트는 1단계대로 로깅만 — 영속화는 여전히 범위 밖).

## 8. 실시간 상태 전파

녹화 시작/완료를 Phase 2의 broadcaster(LiveKit data channel)로 룸에 broadcast한다:
- `recording.started` — 시작 시(누가 시작했는지 포함) → 프론트가 "● 녹화 중" 표시
- `recording.ready` — 완료 시(recording id) → 다시보기 목록 갱신 알림

Phase 2의 `chat` 이벤트와 동일한 `{type, data}` JSON 규약(camelCase)을 따른다.

## 9. 컴포넌트별 책임

### 9.1 `internal/recording` (제어평면)
- Egress 시작/중지 래핑(LiveKit `EgressClient`의 RoomComposite egress).
- recordings 서비스: 상태 전이(start→active, stop→stopping, webhook→completed/failed),
  중복 시작 방지, presigned URL 발급(MinIO 클라이언트).
- broadcaster(Phase 2 인터페이스)와 db Querier에 의존(인터페이스로 주입, 테스트 fake).

### 9.2 `internal/db`
- recordings 쿼리(sqlc): create, get-by-egress-id, list-by-room, update-on-completion,
  set-status. 마이그레이션 `0002_recordings`.

### 9.3 `internal/api`
- recording 라우트(start/stop/list/playback) 추가.
- webhook 핸들러 업그레이드: 서명 검증 + egress 이벤트 → recording 서비스 호출.

### 9.4 `internal/storage` (또는 recording 내부)
- MinIO 클라이언트 래핑: presigned GET URL 발급. 인터페이스로 추상화.

### 9.5 프론트 (`web`)
- 녹화 시작/중지 버튼(MeetingRoom), "● 녹화 중" 인디케이터(데이터채널 수신).
- 다시보기 목록 컴포넌트 + presigned URL로 `<video>` 재생.
- `api.ts`에 recording 메서드 추가.

### 9.6 인프라
- docker-compose: `egress` + `minio` 서비스. K8s: egress Deployment + MinIO(또는 외부 S3).

## 10. 에러 처리

- **중복 시작**: 룸에 active recording 존재 시 409.
- **egress 시작 실패**: LiveKit 호출 실패 시 recordings 행 미생성, 5xx.
- **egress 실패(비동기)**: `egress_ended`가 에러 상태 → status=`failed`, 프론트에 표시.
- **webhook 서명 실패**: 401, 처리 안 함.
- **미완료 재생 요청**: completed 아닌 녹화의 playback → 409.
- **presigned URL 만료**: 짧은 만료(예: 1시간), 만료 시 재요청.

## 11. 테스트 전략

- **`internal/recording`(Go)**: 시작/중지/상태전이/중복방지/presigned 발급 단위 테스트
  (fake EgressClient + fake broadcaster + fake storage + 테스트 DB 또는 fake Querier).
- **webhook**: 서명 검증(유효/위조 토큰) + egress_ended → recordings completed 전이
  테스트(httptest + fake recording 서비스).
- **sqlc 쿼리**: 테스트 postgres에 recordings CRUD/상태전이 통합 테스트.
- **`internal/api`**: recording 라우트 상태코드(201/409/404/200) httptest.
- **프론트**: 녹화 버튼/인디케이터(데이터채널 이벤트 mock), 다시보기 목록 렌더.
- **E2E**: 실제 스택(LiveKit + Egress + MinIO + 제어평면)에서 시작→중지→webhook 완료→
  MinIO에 파일 생성→목록/presigned 재생 확인(자동 가능한 범위 + 수동 절차 문서화).

## 12. 단계적 구현 (YAGNI)

권장 순서(단일 플랜 내 작업 분해 가이드):
1. 인프라: docker-compose에 egress + MinIO 추가 + 환경변수/설정
2. recordings 마이그레이션 + sqlc 쿼리
3. storage(MinIO presigned) 래핑 + recording egress 래핑(시작/중지)
4. recording 서비스(상태 전이 + 중복 방지 + broadcast)
5. recording API 라우트(start/stop/list/playback)
6. webhook 업그레이드(서명 검증 + egress 이벤트 처리)
7. main 배선
8. 프론트 녹화 버튼/인디케이터 + 다시보기 목록/재생
9. K8s egress + MinIO 매니페스트
10. E2E 검증

## 13. 결정 기록 (요약)

- **Room Composite Egress**: 다시보기는 룸 전체 단일 영상이 가장 일반적·재생 간단.
  track별은 후처리 유연하나 재생/관리 복잡 → 후속.
- **수동 트리거 + 참가자 누구나**: 의도한 녹화만 저장(용량 절약), 호스트/역할 모델은
  Phase 1에 없어 후속. 녹화 상태는 룸 전체에 표시해 투명성 확보.
- **MinIO(S3 호환)**: 자체 클라우드 일관, Egress가 직접 업로드, presigned URL 재생.
- **webhook + 서명 검증**: egress 완료는 비동기라 이벤트 기반 감지가 정석. 서명 검증으로
  엔드포인트 위조 차단(Phase 1/2에서 미룬 webhook 보안을 여기서 완성).
- **presigned URL 재생**: 제어평면 프록시 대신 MinIO 직접 접근 링크로 대역폭/부하 절감.
