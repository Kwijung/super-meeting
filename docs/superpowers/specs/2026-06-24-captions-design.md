# Phase 4 설계: 실시간 자막 (STT)

작성일: 2026-06-24
선행: Phase 1 코어 회의 + Phase 2 채팅 + Phase 3 녹화 완료(master)

## 1. 개요

회의 참가자가 자막을 켜면, Python LiveKit Agent가 룸에 참가해 각 참가자의 오디오를
self-hosted Whisper로 실시간 전사한다. 자막은 LiveKit Transcription API로 publish되어
프론트(LiveKit Components)에 실시간 표시되고, 동시에 제어평면을 통해 PostgreSQL에
영속화되어 회의록 다시보기와 후속 Phase의 요약 입력이 된다.

이 단계의 핵심 가치는 사용자가 강조한 "최신 트렌드" — LiveKit Agents(Python) +
실시간 STT는 2026년 실시간 AI 스택의 정중앙이다. 회의 음성은 self-hosted Whisper로
처리해 자체 클라우드 밖으로 나가지 않는다(사내 회의 프라이버시).

## 2. 요구사항

| 항목 | 결정 |
|---|---|
| 범위 | 실시간 자막(STT)만 |
| STT 엔진 | self-hosted Whisper (faster-whisper). 회의 음성 외부 전송 없음 |
| 에이전트 | Python LiveKit Agent (livekit-agents SDK) |
| 실시간 전파 | LiveKit Transcription API (프론트 Components 렌더) |
| 영속화 | PostgreSQL `transcripts` (화자 identity + 타임스탬프) |
| 활성화 | 수동 토글 (참가자가 자막 켜기/끄기) |
| 화자 식별 | 참가자 오디오 트랙별 STT → 트랙의 participant identity |

스코프 경계(이 스펙 밖, 후속):
- 회의 요약(Claude LLM) — 트랜스크립트를 입력으로 하는 다음 Phase
- 노이즈 억제(Krisp/RNNoise), 실시간 번역/다국어, 자막 편집
- Deepgram 등 클라우드 STT 옵션

## 3. 아키텍처 / 데이터 흐름

```
  브라우저(React)
   │ ① "자막 켜기": POST /api/rooms/{room}/captions/start
   ▼
  제어평면(Go) ── ② AgentDispatch(CreateDispatch: agent="caption", room) ──▶ LiveKit
   │                                                                          │
   │                                            ③ STT 에이전트가 룸 참가      ▼
   │                                               (audio-only 구독)    LiveKit SFU
   │                                                                          │
   │   STT 에이전트(Python)                                                   │
   │   - 참가자별 오디오 트랙 구독 ◀──────────────────────────────────────────┘
   │   - faster-whisper STT (트랙=참가자 → speaker identity)
   │   - ④ LiveKit Transcription publish ──▶ 프론트 Components 실시간 자막 렌더
   │   - ⑤ POST /api/rooms/{room}/transcripts (내부 인증) ──▶ 제어평면
   ▼                                                              │
  PostgreSQL(transcripts) ◀───────────────────────────────────────┘ ⑥ 저장

  "자막 끄기": POST .../captions/stop → 제어평면이 DeleteDispatch → 에이전트 룸 이탈
  회의록: GET /api/rooms/{room}/transcripts → 저장된 자막(화자·시간) 조회
```

핵심: 실시간 표시는 LiveKit native Transcription(에이전트가 직접 publish, 프론트가
Components로 렌더), 영속화는 제어평면 REST 경유. 자막은 **append-only 스트림**이라
(편집/삭제 없음) 이 이중 경로의 불일치 부담이 Phase 2 채팅보다 훨씬 작다.

## 4. STT 에이전트 (Python, 신규 서비스 `agent/`)

- `livekit-agents` Python SDK 기반의 워커. LiveKit이 디스패치하면 `JobContext`로 룸에
  연결, `AutoSubscribe.AUDIO_ONLY`로 참가자 오디오만 구독.
- 각 참가자 오디오 스트림 → faster-whisper STT → 텍스트 세그먼트(interim/final).
- 산출물:
  1. LiveKit Transcription으로 forward(프레임워크의 transcription forwarding 또는
     `publish_transcription`) — 실시간 표시.
  2. final 세그먼트를 제어평면 내부 API(`POST /transcripts`)로 전송 — 영속화.
- Whisper 모델 크기는 환경변수로 설정(로컬 테스트 `tiny`/`base`, prod `small`+ / GPU).
- 에이전트는 LiveKit URL/key/secret + 제어평면 내부 토큰을 환경변수로 받는다.

> 구현 주의: livekit-agents의 정확한 STT 통합 방식(STT 플러그인 인터페이스 vs 직접
> faster-whisper 호출 + `STTSegmentsForwarder`), transcription publish API, agent
> dispatch 이름 규약은 설치된 SDK 버전 문서로 확인해 맞춘다.

## 5. 데이터 모델 (PostgreSQL, 신규)

### `transcripts`
| 컬럼 | 타입 | 설명 |
|---|---|---|
| `id` | uuid (PK) | 세그먼트 식별자 |
| `room_name` | text | 회의방(인덱스) |
| `speaker_identity` | text | 화자(트랙 참가자 identity) |
| `text` | text | 전사 텍스트(세그먼트) |
| `start_ms` | bigint | 세그먼트 시작(회의 기준 ms 또는 epoch ms) |
| `end_ms` | bigint | 세그먼트 끝 |
| `created_at` | timestamptz | 저장 시각 |

인덱스: `(room_name, start_ms)` — 회의록 시간순 조회.

## 6. 제어평면 (Go) 추가

### 6.1 `internal/caption`
- captions 서비스: `Start(ctx, room)`(LiveKit AgentDispatchService.CreateDispatch로
  caption 에이전트 디스패치) / `Stop(ctx, room)`(DeleteDispatch), 트랜스크립트
  `Append(ctx, seg)`/`List(ctx, room)`. dispatcher·db Querier를 인터페이스로 주입.

### 6.2 `internal/api`
- `POST /api/rooms/{room}/captions/start` → 에이전트 디스패치, 200/201.
- `POST /api/rooms/{room}/captions/stop` → 디스패치 해제, 200.
- `POST /api/rooms/{room}/transcripts` `{speaker, text, startMs, endMs}` → 영속화
  (**내부 인증** — 에이전트만 호출; Authorization으로 공유 토큰/내부 키 검증), 201.
- `GET /api/rooms/{room}/transcripts` → 회의록(시간순), 200.

### 6.3 `internal/db`
- transcripts sqlc 쿼리(append, list-by-room) + 마이그레이션 `0003_transcripts`.

### 6.4 AgentDispatch
- LiveKit `AgentDispatchService`(server-sdk-go/v2)의 CreateDispatch/DeleteDispatch.
  agent 이름(예: `caption`)으로 디스패치. 에이전트 워커가 그 이름으로 등록되어 수신.

## 7. 프론트 (web)

- 자막 토글 버튼(MeetingRoom): on → `captions/start`, off → `captions/stop`.
- LiveKit Components의 transcription 렌더링(실시간 자막 오버레이/패널).
- (선택) 회의록 보기: `GET /transcripts`로 화자·시간 포함 목록.
- `api.ts`에 caption 메서드 추가.

## 8. 인프라

- `agent` Python 서비스: docker-compose + K8s Deployment. LiveKit에 워커로 등록
  (agent 이름 `caption`). Whisper 모델 다운로드/캐시 볼륨.
- 리소스: faster-whisper는 GPU 권장(prod). 로컬은 CPU + `tiny`/`base` 모델(느리지만
  동작). docker-compose는 CPU 기본.
- 에이전트→제어평면 내부 인증 토큰(환경변수).

## 9. 에이전트 ↔ 제어평면 인증

- `POST /transcripts`는 에이전트만 호출하는 내부 엔드포인트. 공유 시크릿(`INTERNAL_API_TOKEN`)
  을 Authorization 헤더로 검증(제어평면·에이전트 양쪽 환경변수). 실패 시 401.
- captions/start/stop은 참가자 호출(Phase 1 sender 약한 경계 계승; 인증 참가자 누구나).

## 10. 에러 처리

- **에이전트 디스패치 실패**: captions/start가 5xx, 자막 미시작.
- **STT 실패/지연**: 해당 세그먼트 누락, 다음 세그먼트 계속(자막은 best-effort 스트림).
- **transcript 영속화 실패**: 로깅(실시간 표시는 이미 LiveKit Transcription으로 됨; DB는
  회의록/요약용이라 일부 누락 허용). 
- **내부 토큰 불일치**: transcripts POST → 401.
- **중복 start**: 이미 caption 에이전트가 디스패치된 룸 → idempotent(재디스패치 무해)
  또는 409(구현 시 결정; LiveKit dispatch 중복 동작에 맞춤).

## 11. 테스트 전략

- **STT 에이전트(Python)**: STT 결과 처리 → transcription publish + 제어평면 전송
  로직 단위 테스트(faster-whisper와 LiveKit room은 mock/fake). 고정 오디오/세그먼트
  픽스처로 세그먼트 → API payload 변환 검증.
- **`internal/caption`(Go)**: Start/Stop(fake dispatcher로 CreateDispatch/DeleteDispatch
  호출 검증), Append/List(fake Querier 또는 테스트 DB).
- **sqlc 쿼리**: 테스트 postgres에 transcripts append/list 통합 테스트.
- **`internal/api`(Go)**: captions start/stop 상태코드, transcripts POST 내부 인증
  (유효/무효 토큰 → 201/401), GET 회의록 httptest.
- **프론트(TS)**: 자막 토글 버튼(start/stop 호출), 회의록 렌더.
- **E2E**: 자막 켜기 → 에이전트 디스패치 → (샘플 오디오 publish) → 자막이 LiveKit
  Transcription으로 표시 + transcripts에 저장 → 회의록 조회. 실제 STT/오디오는 환경
  제약(GPU/오디오 소스)이 있으므로 자동 가능 범위 + 수동/시뮬레이션을 정직히 문서화.

## 12. 단계적 구현 (YAGNI)

권장 순서(단일 플랜 내 작업 분해 가이드):
1. transcripts 마이그레이션 + sqlc 쿼리
2. 제어평면 caption 서비스(AgentDispatch 래핑 + transcript append/list) + 내부 인증
3. captions/transcripts API 라우트
4. main 배선
5. STT 에이전트(Python): 룸 참가 + faster-whisper STT + transcription publish + 제어평면 전송
6. 에이전트 인프라(docker-compose + 모델)
7. 프론트 자막 토글 + transcription 렌더
8. K8s 에이전트 매니페스트
9. E2E 검증

## 13. 결정 기록 (요약)

- **self-hosted Whisper(faster-whisper)**: 회의 음성을 자체 클라우드 밖으로 보내지 않음
  (사내 프라이버시), Phase 1 스펙 기본. 트레이드오프: GPU 권장·운영부담(클라우드 STT는
  후속 옵션).
- **LiveKit Transcription API(실시간) + 제어평면 영속화(경로 A)**: native 자막 렌더링
  (프론트 Components)으로 최신 트렌드에 부합. 자막은 append-only라 이중 경로의 일관성
  부담이 낮음. (B 단일 경로는 Phase 2 일관성은 좋으나 native 렌더링을 못 씀.)
- **수동 토글 활성화**: Whisper 리소스를 필요할 때만 사용(녹화와 일관). 자동(항상)은
  접근성 이점이 있으나 모든 회의에 STT 부담 → 후속.
- **에이전트 = Python(LiveKit Agents)**: STT/실시간 AI의 사실상 표준 생태계. 제어평면
  (Go)·프론트(TS)와 역할별 언어 경계가 깔끔(Phase 0 설계 결정 계승).
- **화자 식별 = 트랙별 STT**: 참가자 오디오 트랙별로 전사하면 트랙의 participant
  identity가 곧 화자(별도 diarization 불필요).
