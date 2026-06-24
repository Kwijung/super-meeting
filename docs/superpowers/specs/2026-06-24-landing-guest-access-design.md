# 설계: 랜딩 페이지 + 게스트 참석 (인증/접근 분리)

작성일: 2026-06-24
선행: Phase 1~3 완료(master). Phase 4 자막은 설계만 됨([captions](2026-06-24-captions-design.md)) — 이 작업이 그보다 먼저.

## 1. 개요

지금까지는 단일 폼(방 이름 + 사용자명 + 비밀번호)에서 바로 회의로 들어갔고, 방 이름은
추측 가능한 자유 텍스트였으며, 모든 참석에 계정이 필요했다. 이 작업은 두 가지를 푼다:

1. **인증(누구냐)과 회의 접근(이 방에 들어와도 되냐)을 분리**한다. 지금은 둘이
   "AUTH_USERS에 있어야 토큰 발급"으로 붙어 있다.
2. 로그인 후 **랜딩 페이지**(회의 만들기 / 참가 / 내 녹화·기록)를 두고, **게스트가
   계정 없이 추측불가 링크 + 이름으로 참석**할 수 있게 한다.

핵심 모델:
- **호스트** = 인증된 사내 사용자(기존 정적 계정). 회의를 만든다.
- **게스트** = 계정 없는 참석자. 추측불가 링크 + 이름으로 입장.
- **회의(meeting)** = 추측불가 ID를 가진 영속 엔티티. 자유 텍스트 방 이름은 폐지.
- 권한: **최소** — 호스트는 "생성자" 라벨만, 녹화·채팅 등은 기존대로 참석자 누구나.

## 2. 요구사항

| 항목 | 결정 |
|---|---|
| 게스트 허가 | 추측불가 링크 = 자격(링크 가진 사람이 이름만 입력하면 입장) |
| 호스트 계정 | 기존 정적 계정(AUTH_USERS) 유지. 회원가입/SSO는 후속 |
| 방 식별자 | 추측불가 ID, 읽기 쉬운 형식(예: `abc-defg-hij`). 자유 이름 폐지 |
| 호스트 권한 | 최소(생성자 라벨만). 녹화/채팅 등은 참석자 누구나 |
| 랜딩 | 로그인 후: 회의 만들기 / 참가(id·링크) / 내 녹화·기록 |

스코프 경계(이 스펙 밖, 후속):
- 회원가입(셀프 가입), SSO/OIDC
- 호스트 전용 권한(녹화/종료/추방), 대기실/비밀번호, 회의 예약·캘린더
- Phase 4 실시간 자막(별도 스펙, 이 다음)

## 3. 핵심 단순화: meeting id = LiveKit room name

**meeting의 추측불가 id를 곧 LiveKit room name으로 쓴다.** 그러면 Phase 2/3/4가 쓰는
`{room}` 경로 파라미터(채팅·녹화·자막 API)가 **그대로 meeting id를 받는다** — 기존 API를
바꾸지 않는다. messages/recordings/transcripts의 `room_name`도 그대로 meeting id가 된다.
이 한 가지 결정이 통합 비용을 크게 줄인다.

## 4. 백엔드 (Go)

### 4.1 `internal/meeting` (신규)
- `meetings` 테이블: `id`(text PK, 추측불가) · `created_by`(호스트 identity) · `title`(text null) · `created_at`(timestamptz).
- 서비스: `Create(ctx, host, title)` → 추측불가 id 생성 후 행 저장(LiveKit room metadata에 타입은 기존대로). `Get(ctx, id)` → 존재/메타(없으면 not-found). `ListByHost(ctx, host)` → 내가 만든 회의.
- id 생성: 충돌·추측 방지를 위해 충분한 엔트로피(예: 9~12자 base32 또는 `xxx-xxxx-xxx` 형식). db Querier·id 생성기를 인터페이스로 주입(테스트 fake).

### 4.2 토큰 발급 (호스트/게스트 분리)
- `POST /api/meetings/{id}/token` (인증된 호스트) → 호스트 토큰. identity = 계정명. meeting 존재 확인.
- `POST /api/meetings/{id}/guest-token` `{name}` → 게스트 토큰. **login 불필요.** meeting이 존재할 때만 발급(없으면 404). identity = 게스트 이름(충돌 회피용 접미 가능, 예: `name#1234`). RoomJoin은 해당 meeting만, 짧은 만료.
- 기존 `POST /api/rooms/{room}/token`(자유 이름)은 위 두 경로로 대체(폐지).

### 4.3 API 라우트
| 메서드 | 경로 | 인증 | 동작 |
|---|---|---|---|
| POST | `/api/meetings` | 호스트 | 회의 생성 → `{id, title, createdBy, createdAt}` (201) |
| GET | `/api/meetings/{id}` | 공개 | 회의 메타(게스트 링크 유효성) | 없으면 404 |
| GET | `/api/meetings` | 호스트 | 내가 만든 회의 목록 |
| POST | `/api/meetings/{id}/token` | 호스트 | 호스트 토큰 |
| POST | `/api/meetings/{id}/guest-token` | 공개 | 게스트 토큰(이름) |

- 인증(호스트 전용 라우트): Phase 1 로그인으로 얻은 사용자 컨텍스트. 현재 `sender` 약한
  경계를 계승하되, 호스트 라우트는 최소한 로그인된 identity를 요구(요청에 identity 동반,
  SSO 도입 시 토큰 기반으로 강화).
- `GET /api/meetings/{id}`와 guest-token은 **공개**(게스트가 미인증 상태로 호출).

### 4.4 `internal/db`
- meetings sqlc 쿼리(create, get, list-by-host) + 마이그레이션 `0003_meetings`(현재 master는 0001_chat·0002_recordings까지 있고 이 작업이 자막보다 먼저이므로 0003. 자막 transcripts 마이그레이션은 그 이후 0004로 번호 조정).

## 5. 프론트 (web) — 라우팅 도입

현재 `App.tsx`의 단일 token 분기를 **react-router**로 재구성(기존 MeetingRoom/ChatPanel/
RecordingControls는 그대로 재사용; room = meeting id).

- `/login` — 로그인 페이지(기존 JoinForm의 로그인 부분을 분리). 성공 → `/`.
- `/` (랜딩, 인증 필요; 미인증 시 `/login`) —
  - **[회의 만들기]** → `POST /api/meetings` → 생성된 id로 `/room/{id}` 이동 + 공유 링크 복사.
  - **[참가]** → id 또는 링크 입력 → `/room/{id}`.
  - **[내 녹화·기록]** → `GET /api/meetings`(내 회의) + 회의별 기존 `recordings`/`transcripts` 조회.
- `/room/{id}` — 회의방:
  - 인증된 사용자 → `POST /meetings/{id}/token`(호스트/사내 사용자) → 입장.
  - 미인증(게스트가 링크로 진입) → **이름 입력 화면** → `POST /meetings/{id}/guest-token` → 입장.
  - 잘못된/없는 id → "회의를 찾을 수 없습니다".
- `api.ts`: `createMeeting`, `getMeeting`, `listMeetings`, `meetingToken`, `guestToken` 추가.
  기존 `getToken`(자유 이름)은 제거/대체.

## 6. 데이터 흐름

```
[호스트]
 로그인 → 랜딩 → [회의 만들기] POST /api/meetings → {id}
   → /room/{id} (호스트 토큰) + 링크 복사 → 회의 입장

[게스트]
 링크 https://app/room/{id} 열기 → (미로그인 감지)
   → GET /api/meetings/{id} (존재 확인) → 이름 입력
   → POST /api/meetings/{id}/guest-token {name} → 회의 입장
```

회의방 안의 채팅/녹화/(향후)자막은 기존 그대로(room = id). 게스트도 채팅·녹화에 참여
(권한 최소 모델 — 참석자 누구나).

## 7. 에러 처리 / 보안

- **추측불가 id가 게스트 자격**: id에 충분한 엔트로피. 미존재 id → 404.
- 게스트 토큰은 해당 meeting RoomJoin만, 짧은 만료(기본 1시간). 게스트 이름 빈값 → 400.
- 호스트 라우트는 로그인 identity 요구. `sender`/identity 약한 신뢰 경계는 Phase 1/2
  결정 계승(SSO로 강화 — 후속).
- 회의 생성은 인증 호스트만(공개 생성 금지 — 무차별 방 생성 방지).

## 8. 테스트 전략

- **`internal/meeting`(Go)**: Create(id 생성·저장), Get(존재/미존재), ListByHost 단위
  테스트(fake Querier + 결정적 id 생성기 주입).
- **토큰(Go)**: 호스트 토큰(인증), 게스트 토큰(login 없이 meeting 존재→발급 / 미존재→404,
  빈 이름→400) httptest.
- **sqlc 쿼리**: 테스트 postgres에 meetings create/get/list 통합.
- **프론트(TS)**: 라우팅(미인증→/login 리다이렉트), 랜딩의 만들기/참가 액션, 게스트
  진입(이름 입력→guest-token) 흐름, 잘못된 id 처리. api 클라이언트 메서드 단위 테스트.
- **E2E**: 호스트 로그인→회의 생성→링크 → 다른 브라우저(미로그인)에서 링크→이름→게스트
  입장 → 같은 방에서 서로 보임. 자동 가능 범위 + 수동 절차 문서화.

## 9. 단계적 구현 (YAGNI)

권장 순서(단일 플랜 내 작업 분해 가이드):
1. meetings 마이그레이션 + sqlc 쿼리
2. `internal/meeting` 서비스(id 생성 + create/get/list)
3. meetings API(생성/조회/목록) + 호스트/게스트 토큰 라우트 + main 배선
4. 프론트 라우팅 도입(react-router) + 로그인 페이지 분리
5. 랜딩 페이지(만들기/참가/내 기록)
6. `/room/{id}` 페이지 + 게스트 이름 입력 진입
7. 기존 자유-이름 token 경로 제거 정리
8. E2E 검증

## 10. 결정 기록 (요약)

- **추측불가 링크 = 게스트 자격**: 마찰 없는 외부 참석(웨비나/특강 대비), 업계 표준.
  방 이름 추측 입장 위험을 추측불가 id로 제거.
- **인증/접근 분리**: 호스트만 인증(회의 생성), 게스트는 링크 자격으로 접근. 사내 보안과
  외부 참석 편의를 동시에.
- **meeting id = room name**: Phase 2/3/4의 `{room}` API를 그대로 재사용하는 최대 단순화.
- **호스트 권한 최소**: 생성자 라벨만, 권한 체계는 후속(현 sender 약한 경계에서 권한
  강제는 인증 강화가 선행돼야 함).
- **정적 계정 유지**: 이번 스코프는 접근/랜딩에 집중. 회원가입/SSO는 별도 후속.
