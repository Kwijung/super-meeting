# 설계: 회의실 + 생성 플로우 Zoom식 리디자인

작성일: 2026-06-26
선행: 코어 회의/채팅/녹화 + 랜딩/게스트 + Daylight UI + 이모지 리액션 + 화이트보드 완료(master). 실배포(K8s+LB) 진행 중. 본 작업은 인룸 UX 품질 개선.
승인 목업: `scratchpad/room-redesign-mockup.html` (Zoom식 풀 커스텀, 다크 인룸 톤 + 브랜드 블루).

## 1. 개요 / 문제

현재 회의실은 LiveKit 프리빌트 `<VideoConference/>` 위에 독립 위젯들(커스텀 `ChatPanel`, 떠다니는 리액션 바·화이트보드 토글·녹화 컨트롤)이 덧붙은 구조다. 결과: **컨트롤이 5군데로 흩어지고, 채팅이 둘(LiveKit 기본 + 커스텀)로 중복**되어 어수선하다. 생성 플로우는 "만들기"를 누르면 **링크 복사/디바이스 확인 없이 곧장 방으로** 떨어진다.

목표: Zoom식 단일 멘탈모델 — **하단 통합 컨트롤바 + 깔끔한 비디오 그리드(갤러리/발표자) + 우측 슬라이드 패널 + 상단바**, 그리고 **입장 전 미리보기(Pre-join)** 와 **생성 후 링크 공유 단계**.

비목표(YAGNI): 가상배경, 소회의실, 대기실/승인, 손들기 큐, 레이아웃 드래그/리사이즈, 백엔드 변경, **인룸 디바이스 전환 드롭다운**(Pre-join에서 선택; 인룸은 토글만).

## 2. 아키텍처

LiveKit 프리빌트 `<VideoConference/>`를 제거하고 **하위 빌딩블록으로 커스텀 인룸을 조립**한다. `<LiveKitRoom>` 래퍼와 `roomOptions`(adaptiveStream `pixelDensity:"screen"`, dynacast, simulcast h180/h360)는 **그대로 유지** → 50인 최적화 보존. `<VideoConference/>`가 내장하던 `<RoomAudioRenderer/>`를 직접 마운트해야 한다(원격 오디오 재생).

사용할 LiveKit API(`@livekit/components-react` / `livekit-client`):
- `useTracks([Track.Source.Camera, Track.Source.ScreenShareMedia? ScreenShare])` — 타일 소스.
- `GridLayout`(갤러리) / `FocusLayoutContainer`+`FocusLayout`+`CarouselLayout`(발표자) 또는 동등 구성.
- `ParticipantTile`(LiveKit) — 비디오·이름·음소거·발언 테두리 기본 제공. 커스텀 스타일은 CSS 변수/래퍼로.
- `TrackToggle`(source=Microphone / Camera / ScreenShare) — 토글 + 상태.
- `useLocalParticipant`, `useParticipants`, `useRoomContext`.
- `RoomAudioRenderer`.
- Pre-join: LiveKit `<PreJoin>` 컴포넌트(카메라·마이크 프리뷰 + 디바이스 선택 + username) 사용. `onSubmit(values)` → `{videoEnabled, audioEnabled, videoDeviceId, audioDeviceId, username}`. 이 값을 `<LiveKitRoom>`에 초기 디바이스/활성 상태로 전달.

데이터 흐름은 불변: 토큰 발급(`meetingToken`/`guestToken`), 채팅·리액션·화이트보드 모두 기존 데이터채널 경로 유지. Pre-join이 디바이스 선택을 모아 LiveKitRoom에 넘기는 것만 추가.

## 3. 파일 구조

신규 `web/src/room/` 디렉터리(인룸 전용 단위들):

- **`room/viewMode.ts`** (순수, 단위테스트) — `ViewMode = "gallery" | "speaker"`; `PanelKind = "none" | "chat" | "participants"`. 화면공유 존재 시 자동 발표자 전환 헬퍼 `effectiveViewMode(userChoice, hasScreenShare): ViewMode`.
- **`room/useElapsed.ts`** — `useElapsed(startMs: number | null): string` — `null`이면 빈 문자열, 아니면 `m:ss`/`h:mm:ss` 포맷. 포맷 함수 `formatElapsed(seconds): string`는 순수·단위테스트.
- **`room/useRecording.ts`** — 기존 `RecordingControls`의 시작/정지/경과/상태 로직을 훅으로 추출: `useRecording(room, identity)` → `{ recording: boolean, recId: string|null, elapsed: string, actionInFlight: boolean, start(): Promise<void>, stop(): Promise<void>, error?: string }`. 데이터채널 `recording.*` 수신·상태 동기화 동작 보존.
- **`room/TopBar.tsx`** — props `{ title?: string; recording: boolean; recElapsed: string; view: ViewMode; onView(v): void; roomId: string }`. 좌: 브랜드+제목. 중: REC 표시(녹화 중일 때). 우: 갤러리/발표자 세그먼트 토글 + "초대 링크" 버튼(클릭 시 `${origin}/room/${roomId}` 클립보드 복사, best-effort + 토스트/인라인 피드백).
- **`room/Stage.tsx`** — props `{ view: ViewMode }`. `useTracks`로 카메라+화면공유 트랙 수집. 화면공유 트랙 있으면 발표자 레이아웃으로 강제(`effectiveViewMode`). 갤러리=`GridLayout`, 발표자=포커스(공유/발언자 큰 화면 + 나머지 캐러셀). 각 타일은 `ParticipantTile`(발언 테두리·이름·음소거 기본). 셀프뷰 포함. 빈 상태(혼자) 처리.
- **`room/ControlBar.tsx`** — props `{ identity: string; participantCount: number; activePanel: PanelKind; onPanel(p): void; recording; onToggleRecord(); recInFlight; onToggleWhiteboard(); whiteboardOpen; onLeave() }`. 버튼: 마이크(`TrackToggle` Microphone)·비디오(`TrackToggle` Camera)·화면공유(`TrackToggle` ScreenShare)·참가자(패널 토글, 카운트 표시)·채팅(패널 토글)·리액션(팝오버)·화이트보드(토글)·녹화(토글)·나가기(빨강). 켜짐=파랑 강조, 꺼짐(마이크/비디오 off)=빨강. v1 인룸은 **토글만**(디바이스 선택은 Pre-join에서 수행).
- **`room/ReactionsButton.tsx`** — 컨트롤바용 리액션 팝오버. 기존 `reactions.ts`(`buildReaction`/`parseReaction`/`REACTION_EMOJIS`) 재사용 + `useDataChannel` 송신. 떠다니는 애니메이션 수신/표시는 기존 `ReactionsOverlay`의 오버레이 부분을 **유지**(Stage 위에 마운트). 즉 ReactionsOverlay는 "수신+floating"만, 송신 바는 컨트롤바 팝오버로 이동.
- **`room/SidePanel.tsx`** — props `{ kind: PanelKind; onClose(); room; identity }`. 우측 슬라이드 컨테이너. `kind==="chat"`이면 `ChatPanel`, `"participants"`이면 참가자 목록(`useParticipants` 기반 이름·마이크·비디오 상태). 헤더 + 닫기.
- **`web/src/PreJoin.tsx`** — props `{ meetingTitle?: string; defaultName?: string; nameEditable: boolean; roomId: string; onJoin(opts: JoinOptions): void }`. `JoinOptions = { name: string; videoEnabled: boolean; audioEnabled: boolean; videoDeviceId?: string; audioDeviceId?: string }`. LiveKit `<PreJoin>` 활용 + 초대링크 복사 행. 권한 거부/디바이스 없음 graceful(미리보기 없이도 입장 가능).

수정:
- **`web/src/MeetingRoom.tsx`** — 재작성. props에 `joinOptions` 추가. `<LiveKitRoom ... video={joinOptions.audio/videoEnabled} audio=... >` 초기 상태 + 디바이스 적용. 내부: `<RoomAudioRenderer/>` + `<TopBar/>` + `<Stage/>` + (`whiteboardOpen`이면 화이트보드 오버레이) + `<ReactionsOverlay/>`(floating) + `<SidePanel/>` + `<ControlBar/>`. 뷰모드·패널·화이트보드 상태는 MeetingRoom에서 관리.
- **`web/src/RoomPage.tsx`** — 상태에 `prejoin` 단계 추가. 회의 확인 후 호스트/게스트 **모두** Pre-join 화면 → `onJoin`에서 토큰 발급(host=`meetingToken`, guest=`guestToken(name)`) → `in-room`으로 `joinOptions` 전달. 게스트 이름 입력은 Pre-join의 name 필드로 통합(기존 별도 guest-form 대체).
- **`web/src/LandingPage.tsx`** — 생성 플로우. "만들기" 성공 시 즉시 navigate 하지 않고 **"회의 생성됨" 상태**(공유 링크 크게 + 복사 버튼 + "회의 시작" 버튼)를 카드에 표시 → "회의 시작" 클릭 시 `/room/{id}`로 이동(→ Pre-join). 참가/내 기록 섹션은 유지, 스타일 정리.
- **`web/src/ChatPanel.tsx`** — SidePanel 안에 맞게 컨테이너/스타일 조정(고정 사이드바 → 패널 내부 채움). 데이터채널 로직 불변.
- **`web/src/RecordingControls.tsx`** — 제거(로직은 `useRecording` 훅으로 이전). 버튼은 ControlBar, 표시는 TopBar.
- **`web/src/ReactionsOverlay.tsx`** — 송신 바 제거, 수신+floating만 남김(또는 floating 전용 컴포넌트로 축소). 송신은 `ReactionsButton`.
- **`web/src/WhiteboardRoom.tsx`** — 자체 떠다니는 토글 제거(토글은 ControlBar). 열림 상태는 MeetingRoom에서 주입(`open` prop), 패널은 Stage 위 오버레이.
- **`web/src/theme.css`** — 신규: `.topbar-room`, `.seg`/`.seg button`, `.stage`/`.tile-*`, `.controls`/`.ctrl`(on/off)/`.leave`, `.side-panel`, `.prejoin`/`.pj-*`, 리액션 팝오버. 기존 room 토큰(`--room-*`) 재사용.

## 4. UI / 동작 상세

**회의실** (목업 "회의실" 탭):
- 상단바: 브랜드 · 제목 · (녹화 중) REC 점멸 + 경과 · 갤러리/발표자 토글 · 초대링크.
- Stage: 갤러리=균등 그리드(많으면 페이지네이션은 LiveKit GridLayout 기본). 발표자=공유/발언자 큰 화면 + 캐러셀. 화면공유 시작되면 자동 발표자. 발언자 파란 테두리, 이름·음소거 뱃지(ParticipantTile 기본). 셀프뷰 표시.
- 우측 패널: 채팅 또는 참가자, 한 번에 하나. 컨트롤바 버튼이 active 상태 표시. 패널 열려도 Stage는 줄어들며 유지.
- 하단 컨트롤바: 중앙 정렬 아이콘 버튼군 + 우측 빨강 "나가기". 마이크/비디오 off는 빨강.

**입장 전(Pre-join)** (목업 "입장 전" 탭):
- 카메라 미리보기 + 마이크/카메라 켜고끄기 + 디바이스 선택 + 표시 이름(게스트는 입력, 로그인 호스트는 기본값/수정 가능) + 초대 링크 복사 + "입장".
- 권한 거부/장치 없음: 미리보기 영역에 안내, 마이크/카메라 off로 입장 허용.

**생성 플로우**:
- LandingPage "만들기" → API 생성 성공 → "생성됨" 카드(링크 크게 + 복사 + "회의 시작"). "회의 시작" → `/room/{id}` → Pre-join.

## 5. 테스트

- **단위(vitest)**: `viewMode.ts`(effectiveViewMode: 화면공유 있으면 speaker 강제, 없으면 사용자 선택), `formatElapsed`(0→"0:00", 65→"1:05", 3725→"1:02:05"), 디바이스 헬퍼가 있으면 그 로직. 기존 chat/reactions/whiteboard/recording 순수모듈 테스트 유지.
- **빌드**: `tsc + vite build` 무에러, 번들 정상.
- **Playwright 단일 클라**: Pre-join 렌더·입장 → 회의실 진입, 컨트롤바 토글(마이크/비디오/패널/뷰모드) 동작, 채팅 패널 송수신(단일), 콘솔 severe 0. 다중참가자 미디어 동기화는 환경 의존(실배포에서 별도 실측).
- **회귀**: 중복 채팅 제거 후 채팅 1개만 존재, 기존 리액션/화이트보드/녹화 기능 컨트롤바에서 동작.

## 6. 결정 기록

- **프리빌트 제거 + 커스텀 조립**: Zoom식 단일 컨트롤바·일관 패널을 위해 `<VideoConference/>` 대신 하위 컴포넌트 사용. `roomOptions`/50인 최적화는 보존.
- **LiveKit `<PreJoin>` 채택**: 카메라·마이크 프리뷰/디바이스 선택을 직접 만들지 않고 검증된 컴포넌트 사용(YAGNI).
- **채팅 단일화**: 프리빌트 제거로 LiveKit 내장 채팅이 사라지므로, 기존 커스텀 `ChatPanel`(데이터채널)을 유일 채팅으로.
- **기존 기능 로직 보존**: 리액션·화이트보드·녹화는 데이터채널/순수모듈 로직을 재사용하고 배치만 컨트롤바/패널로 이동 → 회귀 위험 최소화.
- **게스트 이름 입력을 Pre-join으로 통합**: 별도 guest-form 대신 Pre-join name 필드 하나로.
