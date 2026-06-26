# 회의실 + 생성 플로우 Zoom식 리디자인 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** LiveKit 프리빌트 `<VideoConference/>`를 커스텀 레이아웃으로 교체해 Zoom식 통합 컨트롤바·갤러리/발표자 뷰·우측 슬라이드 패널·입장 전 미리보기·생성 후 링크공유 단계를 제공한다.

**Architecture:** `<LiveKitRoom>` 래퍼와 `roomOptions`(adaptiveStream/dynacast/simulcast)는 유지하고, 내부를 LiveKit 하위 컴포넌트(`useTracks`,`GridLayout`,`FocusLayout`,`ParticipantTile`,`TrackToggle`,`RoomAudioRenderer`)로 재조립한다. 기존 기능(채팅·리액션·화이트보드·녹화)은 데이터채널/순수모듈 로직을 재사용하고 배치만 컨트롤바/패널로 옮긴다.

**Tech Stack:** React 19 + TS + Vite + vitest, `@livekit/components-react ^2.9.21`, `livekit-client ^2.19.2`, CSS 토큰(theme.css).

## Global Constraints

- 와이어/이벤트는 camelCase 유지(`{type,data}` 데이터채널 규약). DTO 변경 없음(백엔드 불변).
- 다크 인룸 토큰만 사용: `--room-bg #0E1116 / --room-surface #11161D / --room-surface-2 #161D26(신규) / --room-border #1E2733 / --room-text #E7ECF3 / --room-muted #8A98AB(신규) / --accent #2563EB / --accent-hover #1D4FD7 / --danger #DC2626 / --rec #E5484D / --radius 14px(룸) / --radius-sm 10px`.
- `roomOptions`(adaptiveStream `{pixelDensity:"screen"}`, dynacast true, simulcast h180/h360)는 **그대로 보존** — 50인 최적화.
- `prefers-reduced-motion` 시 애니메이션 비활성(theme.css 전역 규칙 이미 존재 — 새 애니메이션도 이에 종속).
- 채팅은 **하나만**(커스텀 ChatPanel). LiveKit 내장 채팅 미사용(VideoConference 제거로 자동).
- 커밋 트레일러: `Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>`.
- 작업 디렉터리 `web/`. 테스트 `npm test`(vitest), 빌드 `npm run build`(tsc+vite). 브랜치 `master`(세션 관행).

---

### Task 1: 순수 룸 유틸 (viewMode + elapsed)

**Files:**
- Create: `web/src/room/viewMode.ts`
- Create: `web/src/room/viewMode.test.ts`
- Create: `web/src/room/elapsed.ts`
- Create: `web/src/room/elapsed.test.ts`

**Interfaces:**
- Produces: `type ViewMode = "gallery" | "speaker"`; `type PanelKind = "none" | "chat" | "participants" | "recordings"`; `effectiveViewMode(userChoice: ViewMode, hasScreenShare: boolean): ViewMode`; `formatElapsed(seconds: number): string`.

- [ ] **Step 1: Write failing tests** — `web/src/room/viewMode.test.ts`

```ts
import { describe, it, expect } from "vitest";
import { effectiveViewMode } from "./viewMode";

describe("effectiveViewMode", () => {
  it("returns user choice when no screen share", () => {
    expect(effectiveViewMode("gallery", false)).toBe("gallery");
    expect(effectiveViewMode("speaker", false)).toBe("speaker");
  });
  it("forces speaker when a screen share is present", () => {
    expect(effectiveViewMode("gallery", true)).toBe("speaker");
    expect(effectiveViewMode("speaker", true)).toBe("speaker");
  });
});
```

`web/src/room/elapsed.test.ts`:

```ts
import { describe, it, expect } from "vitest";
import { formatElapsed } from "./elapsed";

describe("formatElapsed", () => {
  it("formats under an hour as m:ss", () => {
    expect(formatElapsed(0)).toBe("0:00");
    expect(formatElapsed(65)).toBe("1:05");
    expect(formatElapsed(599)).toBe("9:59");
  });
  it("formats an hour or more as h:mm:ss", () => {
    expect(formatElapsed(3725)).toBe("1:02:05");
  });
  it("clamps negatives to 0:00", () => {
    expect(formatElapsed(-5)).toBe("0:00");
  });
});
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `npm test -- src/room`
Expected: FAIL ("Cannot find module './viewMode'" / './elapsed').

- [ ] **Step 3: Implement** — `web/src/room/viewMode.ts`

```ts
export type ViewMode = "gallery" | "speaker";
export type PanelKind = "none" | "chat" | "participants" | "recordings";

/** Screen sharing forces speaker (focus) layout; otherwise honor the user's choice. */
export function effectiveViewMode(userChoice: ViewMode, hasScreenShare: boolean): ViewMode {
  return hasScreenShare ? "speaker" : userChoice;
}
```

`web/src/room/elapsed.ts`:

```ts
/** Formats elapsed seconds as m:ss, or h:mm:ss once past an hour. Negatives clamp to 0:00. */
export function formatElapsed(seconds: number): string {
  const total = Math.max(0, Math.floor(seconds));
  const h = Math.floor(total / 3600);
  const m = Math.floor((total % 3600) / 60);
  const s = total % 60;
  const ss = String(s).padStart(2, "0");
  if (h > 0) return `${h}:${String(m).padStart(2, "0")}:${ss}`;
  return `${m}:${ss}`;
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `npm test -- src/room`
Expected: PASS (5 tests).

- [ ] **Step 5: Commit**

```bash
git add web/src/room/viewMode.ts web/src/room/viewMode.test.ts web/src/room/elapsed.ts web/src/room/elapsed.test.ts
git commit -m "feat(room): pure view-mode + elapsed utils"
```

---

### Task 2: 커스텀 Stage + TopBar (갤러리/발표자) — VideoConference 그리드 교체

**Files:**
- Create: `web/src/room/Stage.tsx`
- Create: `web/src/room/TopBar.tsx`
- Create: `web/src/room/useElapsedClock.ts`
- Modify: `web/src/MeetingRoom.tsx` (전체)
- Modify: `web/src/theme.css` (룸 레이아웃/타일/상단바 스타일 추가)

**Interfaces:**
- Consumes: `effectiveViewMode`, `ViewMode` (Task 1), `formatElapsed` (Task 1).
- Produces: `Stage({ view }: { view: ViewMode })`; `TopBar(props)` (아래 시그니처); `useElapsedClock(startMs: number): string`.

**구현 메모(중요):**
- `<VideoConference/>`는 `<RoomAudioRenderer/>`를 내장하므로, 제거 시 **MeetingRoom에 `<RoomAudioRenderer/>`를 직접 마운트**해야 원격 오디오가 들린다.
- Stage는 `useTracks([{source: Track.Source.Camera, withPlaceholder: true}, {source: Track.Source.ScreenShare, withPlaceholder: false}])`로 트랙을 모은다. 화면공유 트랙 존재 여부로 `effectiveViewMode` 적용.
- 갤러리: `<GridLayout tracks={cameraTracks}><ParticipantTile/></GridLayout>`. 발표자: 공유(또는 첫 화면공유) 트랙을 `<FocusLayout>`, 나머지는 `<CarouselLayout>`.
- 이번 태스크는 **기존 위젯(ReactionsOverlay/Whiteboard/ChatPanel/RecordingControls)을 그대로 유지 마운트**한다(과도기). 통합/제거는 Task 3에서.

- [ ] **Step 1: `web/src/room/useElapsedClock.ts`** — 1초 틱으로 경과 문자열 반환

```ts
import { useEffect, useState } from "react";
import { formatElapsed } from "./elapsed";

/** Ticks every second and returns the elapsed time since startMs as a formatted string. */
export function useElapsedClock(startMs: number): string {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(t);
  }, []);
  return formatElapsed((now - startMs) / 1000);
}
```

- [ ] **Step 2: `web/src/room/TopBar.tsx`**

```tsx
import { Logo } from "../components/Logo";
import { useElapsedClock } from "./useElapsedClock";
import type { ViewMode } from "./viewMode";

type Props = {
  title?: string;
  startMs: number;
  recording: boolean;
  view: ViewMode;
  onView: (v: ViewMode) => void;
  onShowRecordings: () => void;
  onCopyInvite: () => void;
  copied: boolean;
};

export function TopBar({ title, startMs, recording, view, onView, onShowRecordings, onCopyInvite, copied }: Props) {
  const elapsed = useElapsedClock(startMs);
  return (
    <header className="topbar-room">
      <Logo size={24} variant="full" />
      {title && <span className="tb-title">· {title}</span>}
      <span className="tb-clock">{elapsed}</span>
      {recording && (
        <button className="tb-rec" onClick={onShowRecordings} title="녹화 목록/다시보기">
          <span className="tb-rec-dot" /> 녹화 중
        </button>
      )}
      {!recording && (
        <button className="tb-rec-link" onClick={onShowRecordings}>다시보기</button>
      )}
      <div className="seg" role="tablist" aria-label="보기 모드">
        <button className={view === "gallery" ? "on" : ""} onClick={() => onView("gallery")}>갤러리</button>
        <button className={view === "speaker" ? "on" : ""} onClick={() => onView("speaker")}>발표자</button>
      </div>
      <button className="ghost-btn" onClick={onCopyInvite}>{copied ? "복사됨 ✓" : "🔗 초대 링크"}</button>
    </header>
  );
}
```

- [ ] **Step 3: `web/src/room/Stage.tsx`**

```tsx
import {
  useTracks, GridLayout, FocusLayout, FocusLayoutContainer, CarouselLayout, ParticipantTile,
} from "@livekit/components-react";
import { Track } from "livekit-client";
import { effectiveViewMode, type ViewMode } from "./viewMode";

export function Stage({ view }: { view: ViewMode }) {
  const tracks = useTracks(
    [
      { source: Track.Source.Camera, withPlaceholder: true },
      { source: Track.Source.ScreenShare, withPlaceholder: false },
    ],
    { onlySubscribed: false },
  );
  const screenTracks = tracks.filter((t) => t.source === Track.Source.ScreenShare);
  const cameraTracks = tracks.filter((t) => t.source === Track.Source.Camera);
  const mode = effectiveViewMode(view, screenTracks.length > 0);

  if (mode === "speaker") {
    const focus = screenTracks[0] ?? cameraTracks[0];
    const rest = tracks.filter((t) => t !== focus);
    return (
      <div className="stage stage-speaker">
        <FocusLayoutContainer>
          {focus && <FocusLayout trackRef={focus} />}
          <CarouselLayout tracks={rest}>
            <ParticipantTile />
          </CarouselLayout>
        </FocusLayoutContainer>
      </div>
    );
  }
  return (
    <div className="stage stage-gallery">
      <GridLayout tracks={cameraTracks}>
        <ParticipantTile />
      </GridLayout>
    </div>
  );
}
```

- [ ] **Step 4: Rewrite `web/src/MeetingRoom.tsx`** (과도기: 기존 위젯 유지)

```tsx
import { useState } from "react";
import { LiveKitRoom, RoomAudioRenderer } from "@livekit/components-react";
import "@livekit/components-styles";
import { type RoomOptions, VideoPresets } from "livekit-client";
import { LIVEKIT_URL } from "./api";
import { ChatPanel } from "./ChatPanel";
import { RecordingControls } from "./RecordingControls";
import { ReactionsOverlay } from "./ReactionsOverlay";
import { Whiteboard } from "./WhiteboardRoom";
import { Stage } from "./room/Stage";
import { TopBar } from "./room/TopBar";
import type { ViewMode } from "./room/viewMode";

const roomOptions: RoomOptions = {
  adaptiveStream: { pixelDensity: "screen" },
  dynacast: true,
  publishDefaults: { simulcast: true, videoSimulcastLayers: [VideoPresets.h180, VideoPresets.h360] },
};

type Props = { token: string; room: string; identity: string; title?: string; onLeave: () => void };

export function MeetingRoom({ token, room, identity, title, onLeave }: Props) {
  const [view, setView] = useState<ViewMode>("gallery");
  const [startMs] = useState(() => Date.now());
  const [copied, setCopied] = useState(false);

  async function copyInvite() {
    try { await navigator.clipboard?.writeText(`${location.origin}/room/${room}`); setCopied(true); setTimeout(() => setCopied(false), 1500); } catch { /* best-effort */ }
  }

  return (
    <LiveKitRoom
      token={token}
      serverUrl={LIVEKIT_URL}
      options={roomOptions}
      connect={true}
      onDisconnected={onLeave}
      data-lk-theme="default"
      className="room-shell"
      style={{ ["--lk-accent-bg" as string]: "var(--accent)", ["--lk-accent-fg" as string]: "#ffffff" }}
    >
      <RoomAudioRenderer />
      <TopBar title={title} startMs={startMs} recording={false} view={view} onView={setView}
              onShowRecordings={() => {}} onCopyInvite={copyInvite} copied={copied} />
      <div className="room-body">
        <div className="room-main">
          <Stage view={view} />
          <ReactionsOverlay identity={identity} />
          <Whiteboard />
        </div>
        <ChatPanel room={room} identity={identity} />
        <RecordingControls room={room} identity={identity} />
      </div>
    </LiveKitRoom>
  );
}
```

> 참고: `RoomPage.tsx`가 `MeetingRoom`에 `title`을 넘기지 않더라도 optional이므로 빌드 통과. (Task 4에서 title 연결.)

- [ ] **Step 5: `web/src/theme.css`에 룸 레이아웃 스타일 추가** (파일 끝에 append)

```css
/* ── Room layout (redesign) ── */
:root { --room-surface-2:#161D26; --room-muted:#8A98AB; }
.room-shell { height:100vh; display:flex; flex-direction:column; background:var(--room-bg); color:var(--room-text); }
.room-body { flex:1; min-height:0; display:flex; }
.room-main { flex:1; min-width:0; position:relative; overflow:hidden; }
.topbar-room { display:flex; align-items:center; gap:12px; padding:10px 16px; background:var(--room-surface); border-bottom:1px solid var(--room-border); }
.tb-title { color:var(--room-muted); font-size:13px; }
.tb-clock { color:var(--room-muted); font-size:13px; font-variant-numeric:tabular-nums; }
.tb-rec { display:inline-flex; align-items:center; gap:6px; color:var(--rec); font-size:12px; font-weight:600; background:transparent; border:0; cursor:pointer; }
.tb-rec-dot { width:8px; height:8px; border-radius:50%; background:var(--rec); animation:rec-pulse 1.4s infinite; }
.tb-rec-link { background:transparent; border:0; color:var(--room-muted); font-size:12px; cursor:pointer; }
@keyframes rec-pulse { 50% { opacity:.35; } }
.seg { display:flex; margin-left:auto; background:var(--room-bg); border:1px solid var(--room-border); border-radius:999px; padding:3px; }
.seg button { background:transparent; border:0; color:var(--room-muted); font-size:12px; font-weight:600; padding:5px 12px; border-radius:999px; cursor:pointer; }
.seg button.on { background:var(--room-surface-2); color:var(--room-text); }
.ghost-btn { background:var(--room-bg); border:1px solid var(--room-border); color:var(--room-text); font-size:12px; font-weight:600; padding:7px 12px; border-radius:var(--radius-sm); cursor:pointer; }
.stage { position:absolute; inset:0; padding:12px; }
```

- [ ] **Step 6: Build + run tests**

Run: `cd web && npm run build && npm test`
Expected: 빌드 무에러, 기존 테스트 전부 통과. (시각 확인: dev 서버에서 그리드 렌더 + 갤러리/발표자 토글 — 단일 클라.)

- [ ] **Step 7: Commit**

```bash
git add web/src/room/Stage.tsx web/src/room/TopBar.tsx web/src/room/useElapsedClock.ts web/src/MeetingRoom.tsx web/src/theme.css
git commit -m "feat(room): custom Stage + TopBar replace VideoConference grid"
```

---

### Task 3a: 통합 ControlBar + SidePanel(채팅) — 커스텀 채팅 이전, 구 채팅 사이드바 제거

**Files:**
- Create: `web/src/room/ControlBar.tsx`
- Create: `web/src/room/SidePanel.tsx`
- Modify: `web/src/ChatPanel.tsx` (고정폭/borderLeft 제거 → 컨테이너 채움)
- Modify: `web/src/MeetingRoom.tsx` (ControlBar/SidePanel 배선, 구 ChatPanel 사이드바 제거)
- Modify: `web/src/theme.css` (controlbar/side-panel 스타일)

**Interfaces:**
- Consumes: `PanelKind` (Task 1), `ChatPanel({room, identity})` (수정됨).
- Produces: `ControlBar(props)`(아래); `SidePanel({ kind, onClose, room, identity }: { kind: PanelKind; onClose(): void; room: string; identity: string })`.
- `ControlBar` props(이 태스크 버전): `{ activePanel: PanelKind; onPanel(k: PanelKind): void; onLeave(): void }` — 마이크/비디오/화면공유 + 참가자/채팅 토글 + 나가기. (리액션/화이트보드/녹화는 3b/3c에서 prop 추가.)

- [ ] **Step 1: `web/src/room/ControlBar.tsx`** (TrackToggle 사용)

```tsx
import { TrackToggle } from "@livekit/components-react";
import { Track } from "livekit-client";
import type { PanelKind } from "./viewMode";

type Props = {
  activePanel: PanelKind;
  onPanel: (k: PanelKind) => void;
  participantCount: number;
  onLeave: () => void;
};

function togglePanel(cur: PanelKind, want: PanelKind): PanelKind {
  return cur === want ? "none" : want;
}

export function ControlBar({ activePanel, onPanel, participantCount, onLeave }: Props) {
  return (
    <div className="controls">
      <TrackToggle source={Track.Source.Microphone} className="ctrl"><span className="t">마이크</span></TrackToggle>
      <TrackToggle source={Track.Source.Camera} className="ctrl"><span className="t">비디오</span></TrackToggle>
      <TrackToggle source={Track.Source.ScreenShare} className="ctrl"><span className="t">화면 공유</span></TrackToggle>
      <button className={"ctrl" + (activePanel === "participants" ? " on" : "")} onClick={() => onPanel(togglePanel(activePanel, "participants"))}>
        <span className="ic">👥</span><span className="t">참가자 {participantCount}</span>
      </button>
      <button className={"ctrl" + (activePanel === "chat" ? " on" : "")} onClick={() => onPanel(togglePanel(activePanel, "chat"))}>
        <span className="ic">💬</span><span className="t">채팅</span>
      </button>
      <button className="leave" onClick={onLeave}>나가기</button>
    </div>
  );
}
```

> `TrackToggle`은 자체 on/off 상태와 클릭 토글을 제공한다. 라벨 children은 `.t` span. 마이크/비디오 off 시각(빨강)은 `.lk-button[data-lk-enabled="false"]` 대상 CSS로 처리(Step 4).

- [ ] **Step 2: `web/src/room/SidePanel.tsx`**

```tsx
import type { PanelKind } from "./viewMode";
import { ChatPanel } from "../ChatPanel";

type Props = { kind: PanelKind; onClose: () => void; room: string; identity: string };

const TITLES: Record<string, string> = { chat: "채팅", participants: "참가자", recordings: "녹화" };

export function SidePanel({ kind, onClose, room, identity }: Props) {
  if (kind === "none") return null;
  return (
    <aside className="side-panel">
      <div className="sp-head">
        <span>{TITLES[kind]}</span>
        <button className="sp-x" onClick={onClose} aria-label="닫기">✕</button>
      </div>
      <div className="sp-body">
        {kind === "chat" && <ChatPanel room={room} identity={identity} />}
        {/* participants / recordings 패널은 Task 3b/3c에서 추가 */}
      </div>
    </aside>
  );
}
```

- [ ] **Step 3: `web/src/ChatPanel.tsx` 컨테이너 수정** — 최상위 `<div>`의 `style`에서 `width: 300`과 `borderLeft`를 제거하고 `width:"100%"`, `height:"100%"`로. (메시지/입력 로직·데이터채널 불변.)

수정 전 최상위 div style의 `width: 300, ... borderLeft: "1px solid var(--room-border)",` →

```tsx
      style={{
        display: "flex",
        flexDirection: "column",
        width: "100%",
        height: "100%",
        background: "var(--room-surface)",
        color: "var(--room-text)",
        fontFamily: "sans-serif",
        fontSize: 14,
      }}
```

- [ ] **Step 4: `web/src/MeetingRoom.tsx` 배선** — `activePanel` 상태 추가, 구 `<ChatPanel>`/`<RecordingControls>` 사이드바 제거, `<ControlBar>`+`<SidePanel>` 추가, `useParticipants`로 카운트.

room-body 내부를 다음으로 교체:

```tsx
import { useParticipants } from "@livekit/components-react";
import { ControlBar } from "./room/ControlBar";
import { SidePanel } from "./room/SidePanel";
import type { PanelKind } from "./room/viewMode";
// ... MeetingRoom 내부:
const [panel, setPanel] = useState<PanelKind>("none");
// RoomContext 내부에서 카운트를 쓰려면 별도 내부 컴포넌트 필요 → 아래 RoomInner 패턴
```

`useParticipants`는 LiveKitRoom 컨텍스트 안에서만 동작하므로 **MeetingRoom 본문을 내부 컴포넌트 `RoomInner`로 분리**한다(LiveKitRoom의 자식). 최종 구조:

```tsx
export function MeetingRoom({ token, room, identity, title, onLeave }: Props) {
  return (
    <LiveKitRoom token={token} serverUrl={LIVEKIT_URL} options={roomOptions} connect onDisconnected={onLeave}
      data-lk-theme="default" className="room-shell"
      style={{ ["--lk-accent-bg" as string]: "var(--accent)", ["--lk-accent-fg" as string]: "#ffffff" }}>
      <RoomAudioRenderer />
      <RoomInner room={room} identity={identity} title={title} onLeave={onLeave} />
    </LiveKitRoom>
  );
}

function RoomInner({ room, identity, title, onLeave }: { room: string; identity: string; title?: string; onLeave: () => void }) {
  const [view, setView] = useState<ViewMode>("gallery");
  const [panel, setPanel] = useState<PanelKind>("none");
  const [startMs] = useState(() => Date.now());
  const [copied, setCopied] = useState(false);
  const participants = useParticipants();
  async function copyInvite() { try { await navigator.clipboard?.writeText(`${location.origin}/room/${room}`); setCopied(true); setTimeout(() => setCopied(false), 1500); } catch { /* */ } }
  return (
    <>
      <TopBar title={title} startMs={startMs} recording={false} view={view} onView={setView}
              onShowRecordings={() => setPanel("recordings")} onCopyInvite={copyInvite} copied={copied} />
      <div className="room-body">
        <div className="room-main">
          <Stage view={view} />
          <ReactionsOverlay identity={identity} />
          <Whiteboard />
        </div>
        <SidePanel kind={panel} onClose={() => setPanel("none")} room={room} identity={identity} />
      </div>
      <ControlBar activePanel={panel} onPanel={setPanel} participantCount={participants.length} onLeave={onLeave} />
    </>
  );
}
```

> `RecordingControls` import 및 마운트 제거(기능은 Task 3c에서 재배치). `ReactionsOverlay`/`Whiteboard`는 아직 자체 바/토글 보유(3b에서 정리).

- [ ] **Step 5: theme.css — controlbar/side-panel 스타일 추가**

```css
.controls { display:flex; align-items:center; justify-content:center; gap:10px; padding:10px 12px; background:var(--room-surface); border-top:1px solid var(--room-border); }
.ctrl, .controls .lk-button { display:flex; flex-direction:column; align-items:center; gap:4px; background:transparent; border:0; color:var(--room-text); cursor:pointer; min-width:60px; font:inherit; }
.ctrl .ic { width:46px; height:46px; border-radius:12px; background:var(--room-surface-2); border:1px solid var(--room-border); display:grid; place-items:center; font-size:20px; }
.ctrl .t, .controls .lk-button .t { font-size:11px; color:var(--room-muted); }
.ctrl.on .ic { background:rgba(37,99,235,.16); border-color:#2f5fb0; }
.ctrl.on .t { color:#9dc0ff; }
.controls .lk-button[data-lk-enabled="false"] { color:#ff9ea1; }
.leave { margin-left:14px; background:var(--danger); border:0; color:#fff; font-weight:700; font-size:13px; padding:0 20px; height:46px; border-radius:12px; cursor:pointer; }
.side-panel { width:320px; flex-shrink:0; background:var(--room-surface); border-left:1px solid var(--room-border); display:flex; flex-direction:column; }
.sp-head { display:flex; align-items:center; justify-content:space-between; padding:12px 14px; border-bottom:1px solid var(--room-border); font-weight:700; }
.sp-x { background:transparent; border:0; color:var(--room-muted); cursor:pointer; font-size:15px; }
.sp-body { flex:1; min-height:0; display:flex; }
.sp-body > * { flex:1; }
```

- [ ] **Step 6: Build + tests + visual**

Run: `cd web && npm run build && npm test`
Expected: 무에러, 전체 테스트 통과. 시각: 하단 컨트롤바(마이크/비디오/화면공유/참가자/채팅/나가기), 채팅 버튼 클릭 시 우측 패널에 **단일 채팅**. 구 채팅 사이드바·녹화 사이드바 없음.

- [ ] **Step 7: Commit**

```bash
git add web/src/room/ControlBar.tsx web/src/room/SidePanel.tsx web/src/ChatPanel.tsx web/src/MeetingRoom.tsx web/src/theme.css
git commit -m "feat(room): unified ControlBar + SidePanel, chat consolidated"
```

---

### Task 3b: 리액션(팝오버) + 화이트보드(컨트롤바 토글) 이전

**Files:**
- Create: `web/src/room/ReactionsButton.tsx`
- Modify: `web/src/ReactionsOverlay.tsx` (송신 바 제거 → floating 수신 전용)
- Modify: `web/src/WhiteboardRoom.tsx` (자체 토글 제거, `open`/`onToggle` prop화)
- Modify: `web/src/room/ControlBar.tsx` (리액션·화이트보드 버튼 추가)
- Modify: `web/src/MeetingRoom.tsx` (whiteboardOpen 상태, 배선)
- Modify: `web/src/theme.css` (리액션 팝오버)

**Interfaces:**
- Consumes: `REACTION_EMOJIS, buildReaction` (`reactions.ts`), `useDataChannel`.
- Produces: `ReactionsButton({ identity }: { identity: string })`; `Whiteboard({ open, onToggle }: { open: boolean; onToggle: () => void })`; `ReactionsOverlay({ identity })` (송신 제거, 수신 floating만).
- ControlBar props에 추가: `whiteboardOpen: boolean; onToggleWhiteboard(): void; identity: string`.

- [ ] **Step 1: `web/src/room/ReactionsButton.tsx`** — 기존 reactions.ts 재사용, 팝오버에서 송신

```tsx
import { useState, useCallback } from "react";
import { useDataChannel } from "@livekit/components-react";
import { REACTION_EMOJIS, buildReaction } from "../reactions";

const encoder = new TextEncoder();

export function ReactionsButton({ identity }: { identity: string }) {
  const [open, setOpen] = useState(false);
  const { send } = useDataChannel();
  const react = useCallback((emoji: string) => {
    try { send(encoder.encode(JSON.stringify(buildReaction(emoji, identity))), { reliable: true }); } catch (e) { console.error("reaction send failed:", e); }
    setOpen(false);
  }, [send, identity]);
  return (
    <div className="ctrl-pop-wrap">
      {open && (
        <div className="react-pop" role="menu">
          {REACTION_EMOJIS.map((e) => (
            <button key={e} className="react-pop-btn" onClick={() => react(e)} aria-label={`${e} 보내기`}>{e}</button>
          ))}
        </div>
      )}
      <button className={"ctrl" + (open ? " on" : "")} onClick={() => setOpen((o) => !o)}>
        <span className="ic">😀</span><span className="t">리액션</span>
      </button>
    </div>
  );
}
```

> 본인 화면 즉시 표시(self-echo): 송신만으로는 본인에게 안 보인다(LiveKit은 자기 publishData를 echo 안 함). 기존 ReactionsOverlay가 `react` 시 `spawn`을 직접 호출해 즉시 띄웠다. ReactionsButton에서도 동일 UX를 위해, ReactionsOverlay에 **window 커스텀 이벤트** 또는 공유 콜백이 필요. 단순화를 위해 ReactionsButton의 `react`에서 `window.dispatchEvent(new CustomEvent("sm-reaction-self", { detail: { emoji, sender: identity } }))`를 쏘고, ReactionsOverlay가 이를 수신해 `spawn`한다.

ReactionsButton `react`에 추가:

```tsx
    window.dispatchEvent(new CustomEvent("sm-reaction-self", { detail: { emoji, sender: identity } }));
```

- [ ] **Step 2: `web/src/ReactionsOverlay.tsx` 수정** — 송신 바(`.reaction-bar` 블록) 제거, self 이벤트 수신 추가

`react`/`send` 및 반환 JSX의 `<div className="reaction-bar">...</div>` 제거. `useDataChannel(onMessage)` 유지(수신). 추가 effect:

```tsx
  useEffect(() => {
    const h = (e: Event) => { const d = (e as CustomEvent).detail; if (d?.emoji && d?.sender) spawn(d.emoji, d.sender); };
    window.addEventListener("sm-reaction-self", h);
    return () => window.removeEventListener("sm-reaction-self", h);
  }, [spawn]);
```

반환 JSX는 floating만:

```tsx
  return (
    <div className="reactions-overlay">
      {items.map((it) => (
        <div key={it.id} className="reaction-float" style={{ left: `${it.x}%` }}>
          <span className="reaction-emoji">{it.emoji}</span>
          <span className="reaction-name">{it.sender}</span>
        </div>
      ))}
    </div>
  );
```

- [ ] **Step 3: `web/src/WhiteboardRoom.tsx` 수정** — 자체 `.wb-toggle` 버튼 제거, `open`/`onToggle`을 prop으로

`Whiteboard` 시그니처를 `export function Whiteboard({ open }: { open: boolean })`로. 내부의 `const [open, setOpen] = useState(false)` 및 `.wb-toggle` 버튼 제거. `open`이 false면 패널 미표시(기존 토글 로직 그대로, 상태만 외부 주입). 보드 상태/데이터채널/스냅샷 로직 불변.

- [ ] **Step 4: `web/src/room/ControlBar.tsx`에 버튼 추가** — props 확장 + 리액션/화이트보드

props 타입에 `whiteboardOpen: boolean; onToggleWhiteboard: () => void; identity: string` 추가. 채팅 버튼 다음에:

```tsx
      <ReactionsButton identity={identity} />
      <button className={"ctrl" + (whiteboardOpen ? " on" : "")} onClick={onToggleWhiteboard}>
        <span className="ic">✏️</span><span className="t">화이트보드</span>
      </button>
```

import 추가: `import { ReactionsButton } from "./ReactionsButton";`

- [ ] **Step 5: `web/src/MeetingRoom.tsx` 배선** — `whiteboardOpen` 상태 + Whiteboard/ControlBar 연결

`RoomInner`에 `const [wbOpen, setWbOpen] = useState(false);`. `<Whiteboard open={wbOpen} />`. ControlBar에 `whiteboardOpen={wbOpen} onToggleWhiteboard={() => setWbOpen(o => !o)} identity={identity}` 전달.

- [ ] **Step 6: theme.css — 리액션 팝오버**

```css
.ctrl-pop-wrap { position:relative; display:flex; }
.react-pop { position:absolute; bottom:64px; left:50%; transform:translateX(-50%); display:flex; gap:4px; background:var(--room-surface-2); border:1px solid var(--room-border); border-radius:999px; padding:6px 8px; box-shadow:0 8px 24px rgba(0,0,0,.4); }
.react-pop-btn { background:transparent; border:0; cursor:pointer; font-size:22px; line-height:1; padding:4px 6px; border-radius:8px; }
.react-pop-btn:hover { background:var(--room-bg); }
```

- [ ] **Step 7: Build + tests + visual**

Run: `cd web && npm run build && npm test`
Expected: 무에러, reactions/whiteboard 단위테스트 통과. 시각: 리액션은 컨트롤바 버튼→팝오버→클릭 시 본인 화면에 floating, 화이트보드는 컨트롤바 토글로 패널 열림. 떠다니던 리액션 바·화이트보드 토글 사라짐.

- [ ] **Step 8: Commit**

```bash
git add web/src/room/ReactionsButton.tsx web/src/ReactionsOverlay.tsx web/src/WhiteboardRoom.tsx web/src/room/ControlBar.tsx web/src/MeetingRoom.tsx web/src/theme.css
git commit -m "feat(room): reactions popover + whiteboard toggle into ControlBar"
```

---

### Task 3c: 녹화 — useRecording 훅 + RecordingsPanel + 컨트롤바 토글, RecordingControls 제거

**Files:**
- Create: `web/src/room/useRecording.ts`
- Create: `web/src/room/RecordingsPanel.tsx`
- Modify: `web/src/room/ControlBar.tsx` (녹화 토글 버튼)
- Modify: `web/src/room/SidePanel.tsx` (recordings 패널 렌더)
- Modify: `web/src/MeetingRoom.tsx` (useRecording 배선, TopBar recording 연결)
- Delete: `web/src/RecordingControls.tsx`
- Modify: `web/src/theme.css` (녹화 패널 스타일)

**Interfaces:**
- Consumes: `applyRecordingEvent, RecordingState, Recording` (`recording.ts`), `startRecording, stopRecording, listRecordings, getPlaybackURL` (`api.ts`), `useDataChannel`.
- Produces: `useRecording(room: string, identity: string): { recording: boolean; startedBy: string|null; actionInFlight: boolean; refreshSignal: number; start(): Promise<void>; stop(): Promise<void> }`; `RecordingsPanel({ room, refreshSignal }: { room: string; refreshSignal: number })`.
- ControlBar props에 추가: `recording: boolean; recInFlight: boolean; onToggleRecord(): void`.

- [ ] **Step 1: `web/src/room/useRecording.ts`** — RecordingControls의 상태/시작·정지/데이터채널 로직 추출

```ts
import { useState, useCallback } from "react";
import { useDataChannel } from "@livekit/components-react";
import type { ReceivedDataMessage } from "@livekit/components-core";
import { startRecording, stopRecording } from "../api";
import { applyRecordingEvent, type RecordingState } from "../recording";

const decoder = new TextDecoder();
const initial: RecordingState = { isRecording: false, currentRecordingId: null, startedBy: null, refreshSignal: 0 };

export function useRecording(room: string, identity: string) {
  const [state, setState] = useState<RecordingState>(initial);
  const [actionInFlight, setActionInFlight] = useState(false);

  const onMsg = useCallback((msg: ReceivedDataMessage) => {
    try {
      const ev = JSON.parse(decoder.decode(msg.payload));
      if (typeof ev?.type === "string" && ev.type.startsWith("recording.")) setState((p) => applyRecordingEvent(p, ev));
    } catch { /* ignore */ }
  }, []);
  useDataChannel(onMsg);

  const start = useCallback(async () => {
    if (actionInFlight) return;
    setActionInFlight(true);
    try { await startRecording(room, identity); } catch (e) { console.error("startRecording failed:", e); } finally { setActionInFlight(false); }
  }, [actionInFlight, room, identity]);
  const stop = useCallback(async () => {
    if (actionInFlight) return;
    setActionInFlight(true);
    try { await stopRecording(room, identity); } catch (e) { console.error("stopRecording failed:", e); } finally { setActionInFlight(false); }
  }, [actionInFlight, room, identity]);

  return { recording: state.isRecording, startedBy: state.startedBy, refreshSignal: state.refreshSignal, actionInFlight, start, stop };
}
```

- [ ] **Step 2: `web/src/room/RecordingsPanel.tsx`** — RecordingControls의 목록+다시보기 JSX 이식(시작/정지 제외; 시작/정지는 컨트롤바)

```tsx
import { useState, useEffect, useCallback, useRef } from "react";
import { listRecordings, getPlaybackURL } from "../api";
import type { Recording } from "../recording";

function fmtDur(s?: number) { if (s == null) return "—"; const m = Math.floor(s / 60); return `${m}:${String(s % 60).padStart(2, "0")}`; }
function fmtDate(iso: string) { return new Date(iso).toLocaleString("ko-KR", { month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit" }); }

export function RecordingsPanel({ room, refreshSignal }: { room: string; refreshSignal: number }) {
  const [recs, setRecs] = useState<Recording[]>([]);
  const [loading, setLoading] = useState(false);
  const [url, setUrl] = useState<string | null>(null);
  const mounted = useRef(true);
  useEffect(() => () => { mounted.current = false; }, []);
  const refresh = useCallback(() => {
    setLoading(true);
    listRecordings(room).then((r) => { if (mounted.current) setRecs(r); }).catch(console.error).finally(() => { if (mounted.current) setLoading(false); });
  }, [room]);
  useEffect(() => { refresh(); }, [refresh, refreshSignal]);
  async function play(id: string) { try { const u = await getPlaybackURL(id); if (mounted.current) setUrl(u); } catch (e) { console.error(e); } }
  return (
    <div className="rec-panel">
      <div className="rec-head"><span>녹화 목록</span><button onClick={refresh}>{loading ? "…" : "↻"}</button></div>
      {url && <video src={url} controls className="rec-video" />}
      {recs.length === 0 && !loading && <p className="muted" style={{ padding: "8px 14px" }}>녹화 없음</p>}
      {recs.map((r) => (
        <div key={r.id} className="rec-item">
          <div><b>{fmtDate(r.startedAt)}</b> · <span className="muted">{r.startedBy} · {fmtDur(r.durationSeconds)}</span></div>
          {r.status === "completed" && <button className="ghost-btn" onClick={() => play(r.id)}>재생</button>}
          {r.status !== "completed" && <span className="muted">{r.status}</span>}
        </div>
      ))}
    </div>
  );
}
```

- [ ] **Step 3: ControlBar 녹화 버튼** — props에 `recording/recInFlight/onToggleRecord` 추가, 화이트보드 다음에:

```tsx
      <button className={"ctrl" + (recording ? " on" : "")} disabled={recInFlight} onClick={onToggleRecord}>
        <span className="ic" style={recording ? { color: "var(--rec)" } : undefined}>⏺</span><span className="t">{recording ? "녹화 중지" : "녹화"}</span>
      </button>
```

- [ ] **Step 4: SidePanel recordings 렌더** — props에 `refreshSignal: number` 추가, body에:

```tsx
        {kind === "recordings" && <RecordingsPanel room={room} refreshSignal={refreshSignal} />}
```

import: `import { RecordingsPanel } from "./RecordingsPanel";`

- [ ] **Step 5: SidePanel 참가자 목록(인라인)** — `kind === "participants"`일 때 `useParticipants` 기반 목록. SidePanel은 LiveKitRoom 컨텍스트 안이므로 사용 가능.

body에 추가 + 상단 import `import { useParticipants } from "@livekit/components-react";` 후 내부 작은 컴포넌트:

```tsx
function ParticipantsList() {
  const ps = useParticipants();
  return (<div className="plist">{ps.map((p) => (
    <div key={p.sid} className="plist-row"><span>{p.identity}{p.isLocal ? " (나)" : ""}</span>
      <span className="muted">{p.isMicrophoneEnabled ? "🎤" : "🔇"} {p.isCameraEnabled ? "📹" : "—"}</span></div>))}</div>);
}
```
body: `{kind === "participants" && <ParticipantsList />}`

- [ ] **Step 6: MeetingRoom 배선** — `RoomInner`에서 `useRecording` 사용, TopBar/ControlBar/SidePanel 연결, `RecordingControls` import/사용 제거

```tsx
const rec = useRecording(room, identity);
// TopBar: recording={rec.recording}
// ControlBar: recording={rec.recording} recInFlight={rec.actionInFlight} onToggleRecord={() => rec.recording ? rec.stop() : rec.start()}
// SidePanel: refreshSignal={rec.refreshSignal}
```

- [ ] **Step 7: Delete `web/src/RecordingControls.tsx`** (`git rm web/src/RecordingControls.tsx`).

- [ ] **Step 8: theme.css — 녹화 패널**

```css
.rec-panel { flex:1; overflow:auto; }
.rec-head { display:flex; justify-content:space-between; padding:10px 14px; color:var(--room-muted); font-size:12px; }
.rec-head button { background:transparent; border:0; color:var(--room-muted); cursor:pointer; }
.rec-video { width:100%; background:#000; max-height:160px; }
.rec-item { display:flex; align-items:center; justify-content:space-between; gap:8px; padding:8px 14px; border-bottom:1px solid var(--room-border); font-size:12px; }
.plist { padding:6px 0; }
.plist-row { display:flex; justify-content:space-between; padding:8px 14px; border-bottom:1px solid var(--room-border); font-size:13px; }
```

- [ ] **Step 9: Build + tests + visual**

Run: `cd web && npm run build && npm test`
Expected: 무에러, recording 단위테스트 통과, `RecordingControls` 참조 0(빌드로 보증). 시각: 컨트롤바 녹화 토글, 녹화 중 상단 REC 표시, "다시보기"→recordings 패널, 참가자 패널 목록.

- [ ] **Step 10: Commit**

```bash
git add -A web/src/room web/src/MeetingRoom.tsx web/src/theme.css
git rm web/src/RecordingControls.tsx
git commit -m "feat(room): recording toggle + recordings/participants panels; drop RecordingControls"
```

---

### Task 4: Pre-join 화면 + RoomPage 통합 + MeetingRoom JoinOptions

**Files:**
- Create: `web/src/PreJoin.tsx`
- Modify: `web/src/RoomPage.tsx` (prejoin 단계 삽입, 게스트 이름 통합)
- Modify: `web/src/MeetingRoom.tsx` (JoinOptions로 초기 av/디바이스)
- Modify: `web/src/theme.css` (prejoin 스타일)

**Interfaces:**
- Consumes: LiveKit `<PreJoin>` 컴포넌트(`LocalUserChoices = { username, videoEnabled, audioEnabled, videoDeviceId, audioDeviceId }`), `meetingToken/guestToken` (`api.ts`), `getMeeting`.
- Produces: `type JoinOptions = { name: string; videoEnabled: boolean; audioEnabled: boolean; videoDeviceId?: string; audioDeviceId?: string }`; `PreJoin`(아래) — 이름 충돌 피하려 컴포넌트명 `JoinPrep`로 export.
- MeetingRoom props 확장: `{ token, room, identity, title?, join: JoinOptions, onLeave }`.

- [ ] **Step 1: `web/src/PreJoin.tsx`** (LiveKit PreJoin 래핑 + 초대링크)

```tsx
import { useState } from "react";
import { PreJoin as LkPreJoin, type LocalUserChoices } from "@livekit/components-react";
import { Logo } from "./components/Logo";

export type JoinOptions = { name: string; videoEnabled: boolean; audioEnabled: boolean; videoDeviceId?: string; audioDeviceId?: string };

type Props = { roomId: string; meetingTitle?: string; defaultName?: string; onJoin: (opts: JoinOptions) => void };

export function JoinPrep({ roomId, meetingTitle, defaultName, onJoin }: Props) {
  const [copied, setCopied] = useState(false);
  const link = `${location.origin}/room/${roomId}`;
  async function copy() { try { await navigator.clipboard?.writeText(link); setCopied(true); setTimeout(() => setCopied(false), 1500); } catch { /* */ } }
  function submit(c: LocalUserChoices) {
    onJoin({ name: c.username, videoEnabled: c.videoEnabled, audioEnabled: c.audioEnabled, videoDeviceId: c.videoDeviceId, audioDeviceId: c.audioDeviceId });
  }
  return (
    <div className="prejoin-shell">
      <div className="prejoin-head"><Logo size={28} />{meetingTitle && <span className="muted">{meetingTitle}</span>}</div>
      <div data-lk-theme="default" className="prejoin-lk">
        <LkPreJoin onSubmit={submit} defaults={{ username: defaultName ?? "", videoEnabled: true, audioEnabled: true }} joinLabel="입장" userLabel="표시 이름" persistUserChoices />
      </div>
      <div className="invite-row"><span className="muted">초대:</span> <code>{link}</code>
        <button className="ghost-btn" onClick={copy}>{copied ? "복사됨 ✓" : "복사"}</button></div>
    </div>
  );
}
```

- [ ] **Step 2: `web/src/MeetingRoom.tsx` — JoinOptions 적용**

`Props`에 `join: JoinOptions` 추가. `roomOptions`를 디바이스 기본값과 병합해 동적 생성:

```tsx
import type { JoinOptions } from "./PreJoin";
// MeetingRoom 내부에서:
const opts: RoomOptions = {
  ...roomOptions,
  videoCaptureDefaults: { deviceId: join.videoDeviceId },
  audioCaptureDefaults: { deviceId: join.audioDeviceId },
};
// <LiveKitRoom ... options={opts} video={join.videoEnabled} audio={join.audioEnabled} ...>
```

`<LiveKitRoom>`에 `video`/`audio` boolean prop 추가(초기 퍼블리시 상태).

- [ ] **Step 3: `web/src/RoomPage.tsx` — prejoin 단계 삽입**

State 유니온에 추가/교체: `{ phase: "prejoin"; meeting: Meeting }`, `{ phase: "in-room"; token: string; identity: string; join: JoinOptions; title?: string }`. 기존 `guest-form` 단계 제거(이름은 PreJoin에서). 로직:
- meeting 확인 성공 → 호스트/게스트 **공통으로** `{ phase: "prejoin", meeting }`.
- prejoin 렌더: `<JoinPrep roomId={id} meetingTitle={meeting.title} defaultName={identity ?? ""} onJoin={handleJoin} />`.
- `handleJoin(opts)`: 토큰 발급 — `identity`(로그인) 있으면 `meetingToken(id, identity)`, 없으면 `guestToken(id, opts.name)`. 성공 시 `{ phase: "in-room", token, identity: identity ?? opts.name, join: opts, title: meeting.title }`.
- in-room 렌더: `<MeetingRoom token=... room={id} identity=... title=... join=... onLeave={handleLeave} />`.

핵심 코드(handleJoin):

```tsx
async function handleJoin(opts: JoinOptions) {
  if (!id) return;
  setState({ phase: "loading-token" });
  try {
    const token = identity ? await meetingToken(id, identity) : await guestToken(id, opts.name);
    setState({ phase: "in-room", token, identity: identity ?? opts.name, join: opts, title: meetingTitle });
  } catch (err) {
    setState({ phase: "token-error", message: err instanceof Error ? err.message : "입장 실패" });
  }
}
```

> `meetingTitle`은 prejoin 진입 시 보관한 `meeting.title`. guest-left 단계의 "다시 입장"은 `{ phase: "prejoin", meeting }`으로 복귀.

- [ ] **Step 4: theme.css — prejoin**

```css
.prejoin-shell { min-height:100vh; background:var(--room-bg); color:var(--room-text); display:flex; flex-direction:column; align-items:center; justify-content:center; gap:16px; padding:24px; }
.prejoin-head { display:flex; align-items:center; gap:10px; }
.prejoin-lk { width:min(720px,92vw); }
.invite-row { display:flex; align-items:center; gap:10px; background:var(--room-surface); border:1px dashed var(--room-border); border-radius:var(--radius-sm); padding:10px 14px; font-size:12px; }
.invite-row code { color:#9dc0ff; font-family:ui-monospace,monospace; }
```

- [ ] **Step 5: Build + tests + visual**

Run: `cd web && npm run build && npm test`
Expected: 무에러, 전체 테스트 통과. 시각: `/room/{id}` 진입 시 카메라·마이크 미리보기 + 이름 + 디바이스 선택 + 초대링크 → "입장" → 선택한 av 상태로 회의 진입.

- [ ] **Step 6: Commit**

```bash
git add web/src/PreJoin.tsx web/src/RoomPage.tsx web/src/MeetingRoom.tsx web/src/theme.css
git commit -m "feat(room): pre-join preview screen + device/name selection"
```

---

### Task 5: 생성 플로우 — LandingPage 링크 공유 단계

**Files:**
- Modify: `web/src/LandingPage.tsx` (생성 성공 후 "생성됨" 상태: 링크+복사+시작)
- Modify: `web/src/theme.css` (created 카드 보조 스타일 — 필요 시)

**Interfaces:**
- Consumes: `createMeeting` (`api.ts`), `useNavigate`.
- Produces: 동작 변경만(시그니처 불변).

- [ ] **Step 1: `handleCreate` 변경** — 생성 후 즉시 navigate 하지 않고 `createdMeeting` 상태 설정

`LandingPage`에 상태 추가: `const [created, setCreated] = useState<Meeting | null>(null);`. `handleCreate`에서 `navigate(...)` 제거하고 `setCreated(m); setShareLink(link);` (클립보드 복사는 기존 best-effort 유지).

- [ ] **Step 2: "회의 만들기" 섹션 렌더 분기** — `created`가 있으면 생성됨 카드

```tsx
        {created ? (
          <div>
            <p className="muted">회의가 생성되었습니다.</p>
            <p style={{ margin: "8px 0" }}>공유 링크: <a className="link code" href={shareLink}>{shareLink}</a></p>
            <div style={{ display: "flex", gap: 8, marginTop: 12 }}>
              <button className="btn btn-primary" onClick={() => navigate(`/room/${created.id}`)}>회의 시작</button>
              <button className="btn" onClick={() => { navigator.clipboard?.writeText(shareLink!).catch(() => {}); }}>링크 복사</button>
              <button className="btn" onClick={() => { setCreated(null); setShareLink(undefined); setTitle(""); }}>새로 만들기</button>
            </div>
          </div>
        ) : (
          <form onSubmit={handleCreate} style={{ display: "flex", gap: 8 }}>
            {/* 기존 input + 만들기 버튼 그대로 */}
          </form>
        )}
```

(`createError` 표시는 form 분기 안에 유지.)

- [ ] **Step 3: Build + tests + visual**

Run: `cd web && npm run build && npm test`
Expected: 무에러, `parseRoomId` 등 기존 LandingPage 테스트 통과. 시각: "만들기" → 곧장 방으로 가지 않고 링크+복사+"회의 시작" 카드 → "회의 시작" 시 `/room/{id}` → Pre-join.

- [ ] **Step 4: Commit**

```bash
git add web/src/LandingPage.tsx web/src/theme.css
git commit -m "feat(landing): post-create share-link step before joining"
```

---

## Self-Review

**Spec coverage:**
- 프리빌트 제거+커스텀 조립 → Task 2(Stage) + 3a~3c. ✓
- 통합 컨트롤바(마이크/비디오/화면공유/참가자/채팅/리액션/화이트보드/녹화/나가기) → 3a(mic/cam/screen/참가자/채팅/나가기) + 3b(리액션/화이트보드) + 3c(녹화). ✓
- 갤러리/발표자 토글 + 화면공유 자동 포커스 → Task 2(Stage/effectiveViewMode). ✓
- 우측 슬라이드 패널(채팅/참가자/녹화 한 번에 하나) → 3a(채팅) + 3c(참가자/녹화). ✓
- 상단바(제목/시간/REC) → Task 2(TopBar) + 3c(recording 연결). ✓
- 중복 채팅 제거 → 3a(VideoConference 제거로 내장 채팅 사라짐 + 커스텀 ChatPanel 단일). ✓
- Pre-join(카메라/마이크 미리보기+디바이스+이름+초대) → Task 4. ✓
- 생성 후 링크 공유 단계 → Task 5. ✓
- RoomAudioRenderer 직접 마운트 → Task 2 Step 4. ✓
- roomOptions/50인 최적화 보존 → Task 2/4에서 유지. ✓
- 테스트(viewMode/elapsed 단위 + 빌드 + 기존 단위 유지) → Task 1 + 각 태스크 빌드/테스트 스텝. ✓

**Placeholder scan:** "Task 3b/3c에서 추가" 같은 표기는 후속 태스크 명시(전진 참조)로 의도적. 각 태스크는 자체 코드/스텝을 완비. 모호한 "적절히 처리" 류 없음.

**Type consistency:** `JoinOptions`(Task 4 PreJoin.tsx 정의) ← MeetingRoom/RoomPage 일관. `PanelKind`/`ViewMode`(Task 1) ← TopBar/ControlBar/SidePanel/MeetingRoom 일관. `useRecording` 반환 필드(recording/actionInFlight/refreshSignal/start/stop) ← MeetingRoom·ControlBar·SidePanel 사용 일관. ControlBar props는 3a→3b→3c로 누적 확장(각 태스크가 추가 prop 명시).

**참고(구현자):** TrackToggle 라벨 children은 `.t` span만 두면 LiveKit이 아이콘을 자동 렌더한다(별도 .ic 불필요). 이모지 아이콘(👥💬😀✏️⏺)은 임시 — 추후 인라인 SVG로 교체 가능(YAGNI: v1 이모지 허용).
