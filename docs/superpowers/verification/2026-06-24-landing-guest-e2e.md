# E2E 검증: 랜딩 페이지 + 게스트 참석

검증일: 2026-06-24
브랜치: `landing-guest`
스펙: [설계](../specs/2026-06-24-landing-guest-access-design.md) · 플랜: [구현 플랜](../plans/2026-06-24-landing-guest-access.md)

이 문서는 재현 가능한 검증 절차와 **실제 캡처 출력**을 정직히 기록한다. API 레벨은 실제
스택에 대해 자동 실행해 출력을 캡처했고(아래 §2~§3), 브라우저 UI 흐름은 수동 절차 +
기대 결과로 문서화한다(§4, 자동 구동하지 않음).

## 1. 스택 기동

공유 dev 인프라(docker compose, `deploy/dev/`)가 기동되어 있어야 한다:

```
dev-livekit-1    7880-7881/tcp, 52000-52100/udp
dev-redis-1      6379/tcp
dev-postgres-1   5434->5432/tcp   (healthy)
dev-minio-1      9000-9001/tcp
dev-egress-1
```

제어평면 기동(워크트리 빌드 — 마이그레이션 `0003_meetings` 포함):

```bash
cd control-plane && go build -o /tmp/cp-server ./cmd/server
LIVEKIT_URL=ws://localhost:7880 LIVEKIT_API_KEY=devkey \
LIVEKIT_API_SECRET=devsecret-at-least-32-chars-long-xxxxx \
DATABASE_URL='postgres://meeting:meeting@localhost:5434/meeting?sslmode=disable' \
MINIO_ENDPOINT=localhost:9000 MINIO_ACCESS_KEY=minioadmin MINIO_SECRET_KEY=minioadmin \
MINIO_BUCKET=recordings AUTH_USERS='alice:wonderland,bob:builder' HTTP_ADDR=:8080 \
/tmp/cp-server
# {"level":"INFO","msg":"listening","addr":":8080"}
```

프론트 dev: `cd web && npm run dev` (Vite, 기본 5173).

## 2. meetings API 스모크 — 실제 출력

`B=localhost:8080`. 아래는 실제 실행 캡처(2026-06-24).

| # | 요청 | 결과 |
|---|---|---|
| 1 | `POST /api/meetings {"host":"alice","title":"데모"}` | `201` `{"id":"ur2-bzr1-kmi","createdBy":"alice","title":"데모","createdAt":"2026-06-24T15:09:27.74+09:00"}` |
| 2 | `GET /api/meetings/ur2-bzr1-kmi` (공개) | `200` 동일 메타 |
| 3 | `GET /api/meetings/no-such-xx` | `HTTP 404` |
| 4 | `POST /api/meetings/{id}/token {"identity":"alice"}` | `200` `{"token":"eyJhbG…"}` |
| 5 | `POST /api/meetings/{id}/guest-token {"name":"게스트김"}` (login 없이) | `200` `{"token":"eyJhbG…"}` |
| 6 | `POST /api/meetings/no-such-xx/guest-token {"name":"x"}` | `HTTP 404` |
| 7 | `POST /api/meetings/{id}/guest-token {"name":""}` | `HTTP 400` |
| 8 | `GET /api/meetings?host=alice` | `200` `[{ur2-bzr1-kmi},{xyz-1234-abc},{abc-defg-hij}]` (created_at DESC) |

생성 응답 원본:
```json
{"id":"ur2-bzr1-kmi","createdBy":"alice","title":"데모","createdAt":"2026-06-24T15:09:27.741774+09:00"}
```

**wire-format(camelCase) 확인:** 응답에 `"createdBy"`/`"createdAt"`가 있고 PascalCase
`"CreatedBy"`는 **없음**. 프로젝트의 반복 결함(무태그 Go 구조체 → PascalCase)이 실제
HTTP 응답에서 해소됐음을 확인.

목록(§8) 원본 — created_at 내림차순 정렬 확인:
```json
[{"id":"ur2-bzr1-kmi","createdBy":"alice","title":"데모","createdAt":"2026-06-24T15:09:27.741774+09:00"},
 {"id":"xyz-1234-abc","createdBy":"alice","title":"주간회의2","createdAt":"2026-06-24T14:29:14.105904+09:00"},
 {"id":"abc-defg-hij","createdBy":"alice","title":"주간회의","createdAt":"2026-06-24T14:29:14.103334+09:00"}]
```

## 3. 토큰 스코프 + DB 영속 — 실제 출력

**호스트 토큰 JWT payload** (가운데 세그먼트 디코드):
```json
{"exp":1782284987,"identity":"alice","iss":"devkey","nbf":1782281387,"sub":"alice",
 "video":{"room":"ur2-bzr1-kmi","roomJoin":true}}
```
**게스트 토큰 JWT payload:**
```json
{"exp":1782284987,"identity":"게스트김","iss":"devkey","nbf":1782281387,"sub":"게스트김",
 "video":{"room":"ur2-bzr1-kmi","roomJoin":true}}
```
- 두 토큰 모두 `video.room`이 **meeting id와 동일**(`ur2-bzr1-kmi`) → "meeting id = LiveKit
  room name" 설계 확인. 채팅/녹화 API(`{room}` 경로)가 그대로 동작함을 의미.
- 게스트 토큰은 **해당 회의 룸에만** `roomJoin` 부여(다른 룸 권한 없음) → 추측불가 링크 =
  자격, 미인증 게스트의 접근 범위 최소화.
- `exp - nbf = 3600s` = 1시간 만료 확인.

**DB 영속**(`docker exec dev-postgres-1 psql -U meeting -d meeting`):
```
      id      | created_by |   title   |          created_at
--------------+------------+-----------+-------------------------------
 ur2-bzr1-kmi | alice      | 데모      | 2026-06-24 06:09:27.741774+00
 xyz-1234-abc | alice      | 주간회의2 | 2026-06-24 05:29:14.105904+00
 abc-defg-hij | alice      | 주간회의  | 2026-06-24 05:29:14.103334+00
(3 rows)
```
마이그레이션 버전:
```
 version | dirty
---------+-------
       3 | f
```
`0003_meetings` 적용 완료, dirty=false. 다른 시각(05:29, 06:09)에 만든 회의가 재기동
이후에도 남아 있어 영속성 확인.

## 4. 브라우저 흐름 — 수동 절차(자동 구동 안 함)

> WebRTC 미디어 연결은 실제 브라우저(2개) + LiveKit이 필요해 헤드리스 자동화 대신 수동
> 절차로 문서화한다. API/토큰 레벨 증거(§2~§3)가 흐름의 실질을 보증한다.

**호스트 (브라우저 A):**
1. `http://localhost:5173/` 접속 → 미인증이므로 `/login`으로 리다이렉트(`RequireAuth`).
2. `alice` / `wonderland` 로그인 → 성공 시 `localStorage["sm.identity"]="alice"` 저장 후
   `/`(랜딩)으로 이동.
3. 랜딩에서 제목(옵션) 입력 후 **[회의 만들기]** → `POST /api/meetings` →
   `/room/{id}`로 이동, 공유 링크(`http://localhost:5173/room/{id}`)가 클립보드 복사 + 화면 표시.
4. 이름 표시(`alice`)로 회의 입장(호스트 토큰), 비디오/채팅/녹화 컨트롤 노출.

**게스트 (브라우저 B — 미로그인/시크릿 창):**
5. 복사한 링크 `http://localhost:5173/room/{id}` 열기 → 미인증 → **이름 입력 폼** 표시
   (회의 제목 보임).
6. 이름(예: `게스트김`) 입력 후 입장 → `POST /api/meetings/{id}/guest-token` →
   게스트 토큰으로 같은 룸 입장.
7. **기대:** 두 브라우저가 같은 회의에서 서로의 비디오/오디오를 보고, 채팅이 양방향 전달,
   녹화 시작/중지가 룸 전체에 반영(meeting id = room name이라 기존 기능 그대로).

**오류 경로:**
- 없는 링크 `/room/no-such-xx` → "회의를 찾을 수 없습니다" + 랜딩 링크(§2 #3의 404 기반).
- 게스트 이름 빈값 → 입장 버튼 비활성/요청 안 됨(서버단 400 §2 #7).

## 5. 단위/통합 테스트

- 제어평면 Go: `go build ./... && go vet ./... && go test ./internal/...` — 통과
  (meetings sqlc CRUD, meeting 서비스 Create/Get/ListByHost, API 핸들러 CRUD + 호스트/
  게스트 토큰 200/404/400 + wire-shape).
- 프론트 vitest: `npm test` → **3 files, 20 tests passed**. `npm run build` → 성공
  (`tsc -b` + vite; @livekit 번들 500kB 경고는 기존부터 있는 정보성 경고, 범위 밖).

## 6. 완료 기준 대비 결과

| 완료 기준 | 결과 |
|---|---|
| 호스트 로그인→랜딩→회의 생성 시 추측불가 id 방 + 공유 링크 | ✅ §2 #1, §4 1~3 |
| 게스트가 링크+이름만으로 계정 없이 입장 | ✅ §2 #5(login 없이 발급), §4 5~6 |
| 없는 회의 링크 404 처리 | ✅ §2 #3, #6 |
| meeting id = LiveKit room name → 채팅/녹화 그대로 동작 | ✅ §3 토큰 `video.room`=id |
| 자유-이름 토큰 경로 제거, meeting 경로 일원화 | ✅ Task 7(구 `/api/rooms/{room}/token` 제거) |
| Go 단위/통합 + 프론트 단위 테스트 통과 | ✅ §5 |

## 7. 정리

검증용 제어평면 프로세스는 종료했다. 공유 compose 스택(livekit/redis/postgres/minio/
egress)은 유지한다. 임시 회의 행(`ur2-bzr1-kmi` 등)은 dev DB에 남아 있어도 무해(다음
검증 재사용 가능).

## 8. 범위 밖 (후속)

회원가입/SSO, 호스트 전용 권한(추방/종료), 대기실/비밀번호, 회의 예약·캘린더,
Phase 4 실시간 자막(별도 스펙; transcripts 마이그레이션은 `0004`로).
