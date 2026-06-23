# Phase 2 설계: 텍스트 채팅 영속화

작성일: 2026-06-23
선행: [Phase 1 코어 회의](2026-06-23-video-conferencing-design.md) 완료(브랜치 core-meeting)

## 1. 개요

Phase 1(코어 회의: 영상/음성/화면공유)이 동작하는 위에, 회의방 텍스트 채팅을
추가한다. 메시지는 PostgreSQL에 영속화되어 편집·삭제·이력 로드가 가능하고, 멘션과
이모지 리액션을 지원한다. 실시간 전파는 LiveKit 데이터 채널을 사용한다.

설계 원칙은 **단일 진실 소스**다: 제어평면(Go)이 모든 메시지를 받아 DB에 저장한 뒤
LiveKit으로 broadcast한다. 저장과 전파가 한 경로에 묶여 편집·삭제·이력의 일관성을
구조적으로 보장한다.

## 2. 요구사항

| 항목 | 결정 |
|---|---|
| 메시지 | 회의방 참가자 전체에게 보이는 실시간 텍스트 메시지 |
| 멘션 | `@username` 본문 텍스트 + 클라이언트 하이라이트 (알림은 후속) |
| 이모지 리액션 | 메시지별 이모지 토글(사용자당 이모지 1회) |
| 편집/삭제 | 본인 메시지 편집(edited 표시), 삭제(soft delete, tombstone 표시) |
| 이력 | 회의 입장/재접속 시 최근 메시지 로드(페이지네이션) |
| 영속화 | PostgreSQL |
| 실시간 전파 경로 | C — 제어평면 단일 경로(REST 송신 → DB 저장 + LiveKit broadcast) |

스코프 경계(이 스펙 밖, 후속):
- webhook 서명 검증 + 이벤트 영속화 (별도 작업)
- 파일/이미지 첨부 (Phase 후속)
- 멘션 알림, 1:1 DM (후속)

## 3. 아키텍처 / 데이터 흐름

```
  브라우저(React)
   │  ① 송신: POST /api/rooms/{room}/messages {sender, body}
   ▼
  제어평면(Go)  ── ② DB 저장 ──▶ PostgreSQL (messages, message_reactions)
   │
   └─ ③ LiveKit RoomService.SendData(broadcast) ──▶ LiveKit SFU
                                                       │ ④ 데이터 채널 fan-out
                                                       ▼
                                              모든 참가자 브라우저(실시간 수신)

  이력: 브라우저 ──▶ GET /api/rooms/{room}/messages ──▶ 제어평면 ──▶ PostgreSQL
```

핵심: 클라이언트는 **수신만** LiveKit 데이터 채널로 한다. 송신·편집·삭제·리액션은
모두 제어평면 REST를 거치고, 제어평면이 DB 반영 후 broadcast한다. 생성/편집/삭제/리액션
모두 동일 패턴이다.

채팅은 영상과 달리 초저지연이 불필요하므로 송신 REST 왕복(수십~수백 ms)은 허용 가능한
비용이며, 그 대가로 단일 진실 소스의 일관성을 얻는다.

## 4. 데이터 모델 (PostgreSQL)

### `messages`
| 컬럼 | 타입 | 설명 |
|---|---|---|
| `id` | uuid (PK) | 메시지 식별자 (제어평면 생성) |
| `room_name` | text | 회의방 이름 (인덱스) |
| `sender_identity` | text | 발신자 식별자(LiveKit identity) |
| `body` | text | 메시지 본문(멘션 `@username` 포함) |
| `created_at` | timestamptz | 생성 시각 |
| `edited_at` | timestamptz null | 편집 시각(null이면 미편집) |
| `deleted_at` | timestamptz null | 삭제 시각(soft delete; null이면 미삭제) |

인덱스: `(room_name, created_at)` — 이력 조회/페이지네이션용.

### `message_reactions`
| 컬럼 | 타입 | 설명 |
|---|---|---|
| `message_id` | uuid (FK→messages.id) | 대상 메시지 |
| `user_identity` | text | 리액션한 사용자 |
| `emoji` | text | 이모지 |

PK: `(message_id, user_identity, emoji)` — 동일 사용자가 같은 메시지에 같은 이모지를
중복으로 달 수 없음. 토글은 존재하면 삭제, 없으면 삽입.

### 멘션
MVP에서 멘션은 본문에 포함된 `@username` 텍스트다. 별도 테이블이나 알림은 만들지
않는다. 클라이언트가 렌더링 시 `@username` 패턴을 하이라이트한다. (멘션 알림이 필요해지면
후속에서 `message_mentions` 테이블 + 알림 경로를 추가한다.)

## 5. API 표면 (제어평면)

모든 경로는 인증된 사용자 컨텍스트에서 호출된다(Phase 1 인증 재사용; 본인 메시지만
편집/삭제 가능하도록 sender 확인).

| 메서드 | 경로 | 바디 | 동작 |
|---|---|---|---|
| POST | `/api/rooms/{room}/messages` | `{sender, body}` | 저장 + broadcast → 201 메시지 |
| GET | `/api/rooms/{room}/messages?limit&before` | — | 최근 메시지 이력(삭제는 tombstone 포함) |
| PATCH | `/api/messages/{id}` | `{sender, body}` | 본인 메시지 편집 → edited_at + broadcast |
| DELETE | `/api/messages/{id}` | `{sender}` | 본인 메시지 soft delete + broadcast |
| PUT | `/api/messages/{id}/reactions` | `{user, emoji}` | 리액션 토글(추가/제거) + broadcast |

- 페이지네이션: `before`(created_at 또는 id 커서) + `limit`(기본 50). 입장 시 최신 N개,
  위로 스크롤 시 그 이전을 로드.
- 편집/삭제 권한: 요청의 `sender`가 메시지의 `sender_identity`와 일치해야 함(불일치 시 403).
  (Phase 1 정적 인증 기반이므로 sender는 신뢰 경계가 약하지만, SSO 도입 시 토큰에서
  identity를 강제하도록 발전시킨다.)

## 6. 실시간 이벤트 (LiveKit SendData payload)

제어평면이 broadcast하는 JSON payload는 `type` 필드로 분기한다:
- `message.created` — 새 메시지 전체
- `message.edited` — 메시지 id + 새 body + edited_at
- `message.deleted` — 메시지 id (클라이언트는 tombstone 렌더)
- `reaction.changed` — 메시지 id + 해당 메시지의 갱신된 리액션 집계

클라이언트는 데이터 채널 수신 시 `type`으로 분기해 로컬 채팅 상태를 갱신한다.

## 7. 컴포넌트별 책임

각 단위는 단일 책임과 명확한 인터페이스를 가진다.

### 7.1 `internal/db` (제어평면)
- pgx 연결 풀 생성/관리, golang-migrate 기반 스키마 마이그레이션 실행.
- sqlc로 생성된 타입세이프 쿼리 코드(`messages`, `message_reactions` CRUD).
- 마이그레이션 SQL 파일과 sqlc 쿼리 SQL 파일을 보관.

### 7.2 `internal/chat` (제어평면)
- 메시지 서비스: 생성/조회(이력)/편집/삭제/리액션 토글.
- 각 변경 후 broadcaster를 호출해 LiveKit broadcast.
- 권한 확인(sender == 메시지 소유자).
- broadcaster를 인터페이스로 의존(테스트에서 fake 주입).

### 7.3 broadcaster (LiveKit SendData 래핑)
- `Broadcast(ctx, room string, payload []byte) error` 인터페이스.
- LiveKit 구현은 RoomServiceClient의 SendData를 호출. Phase 1의 `room` 패키지에 추가하거나
  `internal/livekit` 공용 클라이언트로 분리(구현 시 결정).

### 7.4 `internal/api` (제어평면)
- 채팅 라우트 추가(섹션 5). 기존 라우터에 chat 핸들러 등록.
- 핸들러는 `chat` 서비스에 위임. JSON 디코드/검증/상태코드 책임만.

### 7.5 `config`
- `DATABASE_URL` 추가(필수). 누락 시 기동 실패.

### 7.6 프론트 (`web`)
- 채팅 패널 컴포넌트: 메시지 목록(멘션 하이라이트, 리액션 표시, tombstone), 입력창,
  이모지 리액션 토글, 본인 메시지 편집/삭제 UI.
- 데이터 채널 수신 훅(LiveKit Components의 데이터 수신 API): `type`별 상태 갱신.
- 입장 시 이력 로드, 위로 스크롤 시 페이지네이션.
- `api.ts`에 채팅 메서드 추가(send/list/edit/delete/react).

## 8. 에러 처리 / 일관성

- **DB 우선 일관성**: 저장 성공 후 broadcast 실패 시 메시지는 DB에 존재하므로 이력
  조회/재접속으로 복구된다. broadcast 실패는 로깅하고 사용자 요청 자체는 성공 처리한다.
- **저장 실패**: 사용자에게 5xx 반환, 메시지 미전송. 클라이언트는 재시도 UI 제공.
- **권한 실패**: 편집/삭제 시 sender 불일치 → 403.
- **순서**: created_at + id로 정렬. 클라이언트는 수신 이벤트를 기존 상태에 머지(id 기준
  중복 제거 — 송신자 자신도 broadcast를 받으므로 멱등 처리).

## 9. 테스트 전략

- **`internal/chat`(Go)**: 메시지 생성/편집/삭제/리액션 로직 단위 테스트. broadcaster는
  fake로 주입(broadcast 호출 여부/payload 검증). DB는 테스트용 PostgreSQL(또는 sqlc 쿼리
  통합 테스트)로.
- **sqlc 쿼리**: 테스트용 PostgreSQL 컨테이너에 마이그레이션 적용 후 쿼리 통합 테스트
  (삽입/조회/페이지네이션/soft delete/리액션 토글).
- **`internal/api`(Go)**: httptest로 채팅 핸들러(상태코드, 권한 403, 검증) — chat 서비스는
  fake 또는 테스트 DB.
- **프론트(TS)**: 채팅 컴포넌트 렌더(멘션 하이라이트, tombstone, 리액션), 데이터 채널
  수신 훅의 `type`별 상태 갱신 단위 테스트(이벤트 mock).
- **E2E**: 두 브라우저에서 메시지 송수신 + 편집/삭제/리액션 실시간 반영, 재접속 시 이력
  로드 확인(수동 절차 + API 스모크).

## 10. 단계적 구현 (YAGNI)

권장 순서(단일 플랜 내 작업 분해의 가이드):
1. PostgreSQL 인프라(docker-compose) + `internal/db`(pgx/sqlc/migrate) + 스키마 마이그레이션
2. `internal/chat` 서비스 + broadcaster 인터페이스(메시지 생성/조회)
3. 채팅 API 라우트(송신/이력) + LiveKit broadcast 배선
4. 편집/삭제/리액션(서비스 + API + 이벤트)
5. 프론트 채팅 패널 + 데이터 채널 수신 + 이력 로드
6. E2E 검증

미루는 것: webhook 영속화, 파일 첨부, 멘션 알림, 1:1 DM.

## 11. 결정 기록 (요약)

- **경로 = C(제어평면 단일 경로)**: 편집·삭제·이력처럼 상태가 있는 채팅은 "한 곳에서
  저장하고 한 곳에서 전파"가 불일치 버그를 원천 차단. 채팅은 초저지연이 불필요해 송신
  REST 왕복 비용이 수용 가능. (대안 A 클라이언트 이중 전송은 빠르지만 두 경로 불일치
  위험; B 제어평면 룸 구독은 리소스·복잡도 과다.)
- **DB 접근 = sqlc + pgx**: raw SQL의 투명성 + 컴파일 타임 타입 안전, 런타임 리플렉션
  없음. 현재 Go 진영 권장 방식(트렌드 정합성). 마이그레이션은 golang-migrate.
- **멘션 = 본문 텍스트 + 클라 하이라이트(MVP)**: 별도 테이블/알림은 YAGNI로 후속.
- **스코프 = 채팅 집중**: webhook 영속화는 독립 관심사라 분리해 플랜을 집중·검증 용이하게.
