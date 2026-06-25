# 협업 화이트보드 (v1) 구현 플랜

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 회의 중 토글로 여는 공유 캔버스에서 참가자들이 함께 펜으로 그리고(색상/실행취소/전체지우기), 늦게 참여한 사람도 현재 보드를 받아 보는 협업 화이트보드를 추가한다.

**Architecture:** 클라이언트 전용. 순수 모듈 `whiteboard.ts`(확장형 element 모델 + 이벤트 fold/검증) + `WhiteboardCanvas`(캔버스 렌더·포인터 드로잉) + `Whiteboard`(LiveKit 데이터채널 송수신 + 보드 상태 + 피어 스냅샷 + 토글/툴바). `MeetingRoom` 영상 스테이지 위에 마운트. 백엔드 변경·영속화 없음.

**Tech Stack:** React 19 + TS + Vite, HTML5 Canvas + Pointer Events, `@livekit/components-react`의 `useDataChannel`, vitest.

## Global Constraints

- 클라이언트가 데이터채널로 직접 broadcast(영속화 없음). 이벤트 `{type,data}` camelCase, **topic 없이** publish(기존 이벤트와 동일하게 모든 `useDataChannel` 구독자가 받고 각자 필터).
- 이벤트 네임스페이스 `whiteboard.*`: `whiteboard.stroke`(data.element), `whiteboard.clear`(data {}), `whiteboard.erase`(data.id), `whiteboard.snapshot.request`(data {}), `whiteboard.snapshot`(data.elements).
- 색 화이트리스트(verbatim): `["#0F1A2B","#2563EB","#DC2626","#16A34A","#F59E0B","#FFFFFF"]`. 화이트리스트 밖 색·잘못된 element는 거부.
- **좌표 정규화 0~1** (캔버스 크기 무관 렌더). element: `{id, type:"stroke", color, width, points:[{x,y}]}` (확장형 union).
- 늦참: 마운트 시 `snapshot.request` → 피어가 `snapshot` 응답 → 요청자는 **첫 스냅샷만** 적용(단일 응답자 선출은 고도화, 중복 응답 허용).
- 공존: chat `applyEvent`는 모르는 type 무시, recording은 `recording.` 프리픽스만, reactions는 `parseReaction`만 → `whiteboard.*`와 충돌 없음. 화이트보드는 `whiteboard.`로 시작하는 이벤트만 처리.
- 기존 기능/로직/`roomOptions`/백엔드 불변. 기존 26 vitest 통과. 색/모서리 브랜드 토큰. `prefers-reduced-motion`은 캔버스 드로잉과 무관(애니메이션 없음).
- 커밋 트레일러: `Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>`

## 파일 구조

- **신규** `web/src/whiteboard.ts` — 타입/색/이벤트 빌더/`applyWhiteboardEvent`/element 검증 (순수, 테스트 대상).
- **신규** `web/src/whiteboard.test.ts` — vitest.
- **신규** `web/src/WhiteboardCanvas.tsx` — `<canvas>` 렌더 + 포인터 드로잉 → `onStroke`.
- **신규** `web/src/Whiteboard.tsx` — 룸 통합(데이터채널 송수신 + 상태 + 스냅샷 + 토글/툴바).
- **수정** `web/src/MeetingRoom.tsx` — 영상 스테이지에 `<Whiteboard />` 마운트.
- **수정** `web/src/theme.css` — 화이트보드 토글/패널/툴바/캔버스 스타일.
- **신규** `docs/superpowers/verification/2026-06-25-whiteboard-verification.md` (Task 4).

---

### Task 1: whiteboard.ts 순수 모듈 (TDD)

**Files:**
- Create: `web/src/whiteboard.ts`, `web/src/whiteboard.test.ts`

**Interfaces:**
- Produces: `type Point={x:number;y:number}`; `type Element={id:string;type:"stroke";color:string;width:number;points:Point[]}`; `WB_COLORS: readonly string[]`; builders `strokeEvent(el)`,`clearEvent()`,`eraseEvent(id)`,`snapshotEvent(els)`,`snapshotRequestEvent()`; `applyWhiteboardEvent(state: Element[], event: unknown): Element[]`; `isElement(raw): boolean`.

- [ ] **Step 1: 실패 테스트 작성** — `web/src/whiteboard.test.ts`

```ts
import { describe, it, expect } from "vitest";
import { applyWhiteboardEvent, strokeEvent, clearEvent, eraseEvent, snapshotEvent, WB_COLORS } from "./whiteboard";

const stroke = (id: string) => ({ id, type: "stroke" as const, color: "#2563EB", width: 3, points: [{ x: 0.1, y: 0.2 }, { x: 0.3, y: 0.4 }] });

describe("whiteboard applyWhiteboardEvent", () => {
  it("appends a stroke", () => {
    const s = applyWhiteboardEvent([], strokeEvent(stroke("a")));
    expect(s).toHaveLength(1); expect(s[0].id).toBe("a");
  });
  it("dedups by id", () => {
    const s1 = applyWhiteboardEvent([], strokeEvent(stroke("a")));
    expect(applyWhiteboardEvent(s1, strokeEvent(stroke("a")))).toHaveLength(1);
  });
  it("clear empties the board", () => {
    const s1 = applyWhiteboardEvent([], strokeEvent(stroke("a")));
    expect(applyWhiteboardEvent(s1, clearEvent())).toEqual([]);
  });
  it("erase removes by id", () => {
    let s = applyWhiteboardEvent([], strokeEvent(stroke("a")));
    s = applyWhiteboardEvent(s, strokeEvent(stroke("b")));
    s = applyWhiteboardEvent(s, eraseEvent("a"));
    expect(s.map((e) => e.id)).toEqual(["b"]);
  });
  it("snapshot replaces state", () => {
    const s1 = applyWhiteboardEvent([], strokeEvent(stroke("old")));
    const s2 = applyWhiteboardEvent(s1, snapshotEvent([stroke("x"), stroke("y")]));
    expect(s2.map((e) => e.id)).toEqual(["x", "y"]);
  });
  it("rejects stroke color outside whitelist", () => {
    expect(applyWhiteboardEvent([], strokeEvent({ ...stroke("z"), color: "#123456" }))).toEqual([]);
  });
  it("rejects malformed element (bad points)", () => {
    const bad = { id: "z", type: "stroke", color: "#2563EB", width: 3, points: [{ x: "a", y: 1 }] };
    expect(applyWhiteboardEvent([], { type: "whiteboard.stroke", data: { element: bad } })).toEqual([]);
  });
  it("ignores non-whiteboard events", () => {
    expect(applyWhiteboardEvent([], { type: "message.created", data: { id: "m" } })).toEqual([]);
  });
  it("ignores malformed payloads", () => {
    expect(applyWhiteboardEvent([], null)).toEqual([]);
    expect(applyWhiteboardEvent([], { type: "whiteboard.stroke" })).toEqual([]);
  });
  it("snapshot.request causes no state change (same ref)", () => {
    const s1 = applyWhiteboardEvent([], strokeEvent(stroke("a")));
    expect(applyWhiteboardEvent(s1, { type: "whiteboard.snapshot.request", data: {} })).toBe(s1);
  });
  it("has 6 colors", () => { expect(WB_COLORS).toHaveLength(6); });
});
```

- [ ] **Step 2: 실패 확인**

Run: `cd web && npm test -- whiteboard`
Expected: FAIL (모듈 미정의).

- [ ] **Step 3: 구현** — `web/src/whiteboard.ts`

```ts
export type Point = { x: number; y: number };
export type Element = { id: string; type: "stroke"; color: string; width: number; points: Point[] };
export type WhiteboardState = Element[];

export const WB_COLORS = ["#0F1A2B", "#2563EB", "#DC2626", "#16A34A", "#F59E0B", "#FFFFFF"] as const;

export type WhiteboardEvent =
  | { type: "whiteboard.stroke"; data: { element: Element } }
  | { type: "whiteboard.clear"; data: Record<string, never> }
  | { type: "whiteboard.erase"; data: { id: string } }
  | { type: "whiteboard.snapshot.request"; data: Record<string, never> }
  | { type: "whiteboard.snapshot"; data: { elements: Element[] } };

export function strokeEvent(element: Element): WhiteboardEvent { return { type: "whiteboard.stroke", data: { element } }; }
export function clearEvent(): WhiteboardEvent { return { type: "whiteboard.clear", data: {} }; }
export function eraseEvent(id: string): WhiteboardEvent { return { type: "whiteboard.erase", data: { id } }; }
export function snapshotEvent(elements: Element[]): WhiteboardEvent { return { type: "whiteboard.snapshot", data: { elements } }; }
export function snapshotRequestEvent(): WhiteboardEvent { return { type: "whiteboard.snapshot.request", data: {} }; }

function isPoint(p: unknown): p is Point {
  return !!p && typeof p === "object" && typeof (p as Point).x === "number" && typeof (p as Point).y === "number";
}
export function isElement(raw: unknown): raw is Element {
  if (!raw || typeof raw !== "object") return false;
  const e = raw as Record<string, unknown>;
  return (
    e.type === "stroke" &&
    typeof e.id === "string" &&
    typeof e.color === "string" && (WB_COLORS as readonly string[]).includes(e.color) &&
    typeof e.width === "number" &&
    Array.isArray(e.points) && e.points.every(isPoint)
  );
}

export function applyWhiteboardEvent(state: WhiteboardState, event: unknown): WhiteboardState {
  if (!event || typeof event !== "object") return state;
  const { type, data } = event as { type?: unknown; data?: unknown };
  if (typeof type !== "string" || !type.startsWith("whiteboard.")) return state;
  if (!data || typeof data !== "object") return state;
  const d = data as Record<string, unknown>;
  switch (type) {
    case "whiteboard.stroke":
      if (!isElement(d.element)) return state;
      if (state.some((el) => el.id === (d.element as Element).id)) return state;
      return [...state, d.element as Element];
    case "whiteboard.clear":
      return [];
    case "whiteboard.erase":
      if (typeof d.id !== "string") return state;
      return state.filter((el) => el.id !== d.id);
    case "whiteboard.snapshot":
      if (!Array.isArray(d.elements) || !d.elements.every(isElement)) return state;
      return d.elements as Element[];
    default:
      return state; // snapshot.request, unknown → no change
  }
}
```

- [ ] **Step 4: 통과 확인**

Run: `cd web && npm test -- whiteboard`
Expected: PASS (11 it).

- [ ] **Step 5: 전체 테스트**

Run: `cd web && npm test`
Expected: 26 + 11 = 37 PASS.

- [ ] **Step 6: 커밋**

```bash
git add web/src/whiteboard.ts web/src/whiteboard.test.ts
git commit -m "feat(whiteboard): element 모델 + 이벤트 fold/검증 순수 모듈 + 테스트"
```

---

### Task 2: WhiteboardCanvas 컴포넌트 (캔버스 렌더 + 포인터 드로잉)

**Files:**
- Create: `web/src/WhiteboardCanvas.tsx`

**Interfaces:**
- Consumes: Task 1 `Element`/`Point`.
- Produces: `export function WhiteboardCanvas({ elements, color, enabled, onStroke, strokeWidth }: { elements: Element[]; color: string; enabled: boolean; onStroke: (el: Element) => void; strokeWidth?: number }): JSX.Element`.

- [ ] **Step 1: 구현** — `web/src/WhiteboardCanvas.tsx`

```tsx
import { useCallback, useEffect, useRef } from "react";
import type { Element, Point } from "./whiteboard";

type Props = {
  elements: Element[];
  color: string;
  enabled: boolean;
  onStroke: (el: Element) => void;
  strokeWidth?: number;
};

function drawStroke(ctx: CanvasRenderingContext2D, el: Element, w: number, h: number) {
  if (el.points.length === 0) return;
  ctx.strokeStyle = el.color;
  ctx.lineWidth = el.width;
  ctx.lineJoin = "round";
  ctx.lineCap = "round";
  ctx.beginPath();
  el.points.forEach((p, i) => {
    const x = p.x * w, y = p.y * h;
    if (i === 0) ctx.moveTo(x, y); else ctx.lineTo(x, y);
  });
  ctx.stroke();
}

export function WhiteboardCanvas({ elements, color, enabled, onStroke, strokeWidth = 3 }: Props) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const drawing = useRef<Point[] | null>(null);

  const redraw = useCallback(() => {
    const canvas = canvasRef.current;
    const ctx = canvas?.getContext("2d");
    if (!canvas || !ctx) return;
    const { width: w, height: h } = canvas;
    ctx.clearRect(0, 0, w, h);
    for (const el of elements) drawStroke(ctx, el, w, h);
    if (drawing.current && drawing.current.length) {
      drawStroke(ctx, { id: "_tmp", type: "stroke", color, width: strokeWidth, points: drawing.current }, w, h);
    }
  }, [elements, color, strokeWidth]);

  // 컨테이너 크기에 캔버스 비트맵 맞추기 + 재드로우
  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const fit = () => {
      const rect = canvas.getBoundingClientRect();
      if (canvas.width !== Math.round(rect.width) || canvas.height !== Math.round(rect.height)) {
        canvas.width = Math.round(rect.width);
        canvas.height = Math.round(rect.height);
      }
      redraw();
    };
    fit();
    const ro = new ResizeObserver(fit);
    ro.observe(canvas);
    return () => ro.disconnect();
  }, [redraw]);

  useEffect(() => { redraw(); }, [redraw]);

  const toNorm = (e: React.PointerEvent): Point => {
    const rect = canvasRef.current!.getBoundingClientRect();
    return { x: (e.clientX - rect.left) / rect.width, y: (e.clientY - rect.top) / rect.height };
  };

  const onDown = (e: React.PointerEvent) => {
    if (!enabled) return;
    (e.currentTarget as HTMLCanvasElement).setPointerCapture(e.pointerId);
    drawing.current = [toNorm(e)];
  };
  const onMove = (e: React.PointerEvent) => {
    if (!enabled || !drawing.current) return;
    drawing.current.push(toNorm(e));
    redraw();
  };
  const finish = () => {
    if (!enabled || !drawing.current) return;
    const points = drawing.current;
    drawing.current = null;
    if (points.length === 0) { redraw(); return; }
    onStroke({ id: crypto.randomUUID(), type: "stroke", color, width: strokeWidth, points });
  };

  return (
    <canvas
      ref={canvasRef}
      className="wb-canvas"
      style={{ touchAction: "none", cursor: enabled ? "crosshair" : "default" }}
      onPointerDown={onDown}
      onPointerMove={onMove}
      onPointerUp={finish}
      onPointerCancel={finish}
    />
  );
}
```

> 비고: onStroke 후 부모가 elements에 추가→재드로우. 그리는 중엔 `drawing` ref를 즉시 렌더해 반응성 확보. id는 `crypto.randomUUID()`(브라우저).

- [ ] **Step 2: 빌드**

Run: `cd web && npm run build`
Expected: 성공(import만으로 컴파일 OK).

- [ ] **Step 3: 커밋**

```bash
git add web/src/WhiteboardCanvas.tsx
git commit -m "feat(whiteboard): 캔버스 렌더 + 포인터 드로잉 컴포넌트"
```

---

### Task 3: Whiteboard 룸 통합 + MeetingRoom 마운트 + 스타일

**Files:**
- Create: `web/src/Whiteboard.tsx`
- Modify: `web/src/MeetingRoom.tsx`, `web/src/theme.css`

**Interfaces:**
- Consumes: Task 1(`applyWhiteboardEvent`/builders/`WB_COLORS`/`Element`), Task 2(`WhiteboardCanvas`), `useDataChannel`.
- Produces: `export function Whiteboard(): JSX.Element` (props 없음 — v1 스트로크는 익명).

- [ ] **Step 1: 구현** — `web/src/Whiteboard.tsx`

```tsx
import { useCallback, useEffect, useRef, useState } from "react";
import { useDataChannel } from "@livekit/components-react";
import type { ReceivedDataMessage } from "@livekit/components-core";
import {
  applyWhiteboardEvent, strokeEvent, clearEvent, eraseEvent, snapshotEvent, snapshotRequestEvent,
  WB_COLORS, type Element,
} from "./whiteboard";
import { WhiteboardCanvas } from "./WhiteboardCanvas";

const encoder = new TextEncoder();
const decoder = new TextDecoder();

export function Whiteboard() {
  const [open, setOpen] = useState(false);
  const [elements, setElements] = useState<Element[]>([]);
  const [color, setColor] = useState<string>(WB_COLORS[1]); // 블루
  const myStrokeIds = useRef<string[]>([]);
  const snapshotApplied = useRef(false);
  const elementsRef = useRef<Element[]>([]);
  const sendRef = useRef<((ev: unknown) => void) | null>(null);

  useEffect(() => { elementsRef.current = elements; }, [elements]);

  const pub = useCallback((ev: unknown) => { sendRef.current?.(ev); }, []);

  const onMessage = useCallback((msg: ReceivedDataMessage) => {
    let event: unknown;
    try { event = JSON.parse(decoder.decode(msg.payload)); } catch { return; }
    const t = (event as { type?: unknown })?.type;
    if (typeof t !== "string" || !t.startsWith("whiteboard.")) return;
    if (t === "whiteboard.snapshot.request") {
      pub(snapshotEvent(elementsRef.current)); // 현재 보드로 응답(요청자가 첫 응답만 적용)
      return;
    }
    if (t === "whiteboard.snapshot") {
      if (snapshotApplied.current) return;
      snapshotApplied.current = true;
    }
    setElements((prev) => applyWhiteboardEvent(prev, event));
  }, [pub]);

  const { send } = useDataChannel(onMessage);
  useEffect(() => {
    sendRef.current = (ev: unknown) => {
      try { send(encoder.encode(JSON.stringify(ev)), { reliable: true }); }
      catch (err) { console.error("whiteboard send failed:", err); }
    };
  }, [send]);

  useEffect(() => { pub(snapshotRequestEvent()); }, [pub]); // 마운트 시 늦참 요청

  const handleStroke = useCallback((el: Element) => {
    myStrokeIds.current.push(el.id);
    setElements((prev) => applyWhiteboardEvent(prev, strokeEvent(el)));
    pub(strokeEvent(el));
  }, [pub]);

  const handleClear = useCallback(() => { setElements([]); pub(clearEvent()); }, [pub]);

  const handleUndo = useCallback(() => {
    const id = myStrokeIds.current.pop();
    if (!id) return;
    setElements((prev) => applyWhiteboardEvent(prev, eraseEvent(id)));
    pub(eraseEvent(id));
  }, [pub]);

  return (
    <>
      <button className="wb-toggle" type="button" onClick={() => setOpen((o) => !o)}>
        {open ? "화이트보드 닫기" : "화이트보드"}
      </button>
      {open && (
        <div className="wb-panel">
          <div className="wb-toolbar">
            {WB_COLORS.map((c) => (
              <button key={c} type="button"
                className={"wb-swatch" + (c === color ? " active" : "")}
                style={{ background: c }} onClick={() => setColor(c)} aria-label={`색상 ${c}`} />
            ))}
            <span className="wb-sep" />
            <button className="wb-tool" type="button" onClick={handleUndo}>실행취소</button>
            <button className="wb-tool" type="button" onClick={handleClear}>전체 지우기</button>
          </div>
          <div className="wb-canvas-wrap">
            <WhiteboardCanvas elements={elements} color={color} enabled onStroke={handleStroke} />
          </div>
        </div>
      )}
    </>
  );
}
```

> 알려진 v1 한계(스코프 밖): 마운트 직후 스냅샷 도착 전에 그린 획은 첫 snapshot 적용 시 교체될 수 있음(거의 즉시 도착이라 실무상 드묾). 단일 응답자 선출 없음(중복 응답 허용, 요청자 첫 응답만 적용).

- [ ] **Step 2: theme.css에 스타일 추가** — 끝에 추가

```css
/* --- 화이트보드 --- */
.wb-toggle {
  position: absolute; top: 12px; left: 12px; z-index: 7;
  background: rgba(17, 22, 29, 0.85); color: var(--room-text);
  border: 1px solid var(--room-border); border-radius: var(--radius-sm);
  padding: 6px 12px; font: inherit; font-weight: 600; cursor: pointer;
}
.wb-toggle:hover { background: var(--accent); border-color: var(--accent); color: #fff; }
.wb-toggle:focus-visible { outline: 2px solid var(--accent); outline-offset: 1px; }
.wb-panel {
  position: absolute; inset: 0; z-index: 6;
  display: flex; flex-direction: column; background: #11161d;
}
.wb-toolbar {
  display: flex; align-items: center; gap: 8px; padding: 10px 12px 10px 120px;
  background: var(--room-surface); border-bottom: 1px solid var(--room-border);
}
.wb-swatch { width: 22px; height: 22px; border-radius: 50%; border: 2px solid transparent; cursor: pointer; padding: 0; }
.wb-swatch.active { border-color: var(--accent); box-shadow: 0 0 0 2px rgba(37, 99, 235, 0.3); }
.wb-sep { width: 1px; height: 22px; background: var(--room-border); margin: 0 4px; }
.wb-tool {
  background: var(--room-bg); color: var(--room-text); border: 1px solid var(--room-border);
  border-radius: var(--radius-sm); padding: 5px 12px; font: inherit; font-size: 13px; cursor: pointer;
}
.wb-tool:hover { background: var(--accent); border-color: var(--accent); color: #fff; }
.wb-canvas-wrap { flex: 1; min-height: 0; background: #fafbfc; }
.wb-canvas { display: block; width: 100%; height: 100%; }
```

> 비고: 툴바 좌측 패딩(120px)은 좌상단 `.wb-toggle`(닫기 버튼)과 안 겹치게 확보. 캔버스 배경은 밝은 보드(#fafbfc)로 가독성.

- [ ] **Step 3: MeetingRoom에 마운트** — `web/src/MeetingRoom.tsx`

상단에 `import { Whiteboard } from "./Whiteboard";` 추가. 영상 스테이지 div(이미 `position:relative`, `VideoConference` + `ReactionsOverlay` 포함)에 `<Whiteboard />`를 추가:

```tsx
      <div style={{ flex: 1, minWidth: 0, overflow: "hidden", position: "relative" }}>
        <VideoConference />
        <ReactionsOverlay identity={identity} />
        <Whiteboard />
      </div>
```
(나머지 `LiveKitRoom`/`options`/`ChatPanel`/`RecordingControls` 불변.)

- [ ] **Step 4: 빌드 + 테스트**

Run: `cd web && npm run build && npm test`
Expected: 빌드 성공(`useDataChannel` `send` 타입은 reactions에서 검증됨), 37 테스트 통과.

- [ ] **Step 5: 커밋**

```bash
git add web/src/Whiteboard.tsx web/src/theme.css web/src/MeetingRoom.tsx
git commit -m "feat(whiteboard): 룸 통합(데이터채널+스냅샷) + 토글/툴바 + 마운트 + 스타일"
```

---

### Task 4: 비주얼/E2E 검증

**Files:**
- Create: `docs/superpowers/verification/2026-06-25-whiteboard-verification.md`

**Interfaces:**
- Consumes: 실행 중 dev 스택(cp-server :8080, Vite :5175, docker compose) + Playwright.

- [ ] **Step 1: dev 스택 기동 + 회의 생성**

docker compose start(없으면 up), control-plane(`AUTH_USERS="alice:wonderland,bob:builder"`), `cd web && npm run dev`(:5175). 회의 1건 생성해 id 확보.

- [ ] **Step 2: Playwright 검증**

스크래치패드 하니스(`channel:"chrome"` + fake media + clipboard-write) 패턴으로:
- 호스트(localStorage identity=alice) `/room/{id}`, 게스트 이름입장.
- 양쪽 "화이트보드" 토글 클릭 → `.wb-panel`/`.wb-canvas` 렌더 확인.
- 호스트가 캔버스에 드래그로 한 획(예: `page.mouse.move/down/move…/up` 또는 `dispatchEvent` pointer 시퀀스) → 게스트 보드 상태(`.wb-canvas` 존재 + 호스트 element 전파)에 반영 확인(렌더 픽셀 단언은 어려우니 stroke 후 양쪽 캡처 + 콘솔 에러 0).
- 늦참: 세 번째 컨텍스트가 입장 후 화이트보드 열기 → snapshot으로 기존 획 수신 확인(캡처).
- "전체 지우기" 동기화 확인. 콘솔 severe 에러 0.

- [ ] **Step 3: 육안 확인**

스크린샷에서: 토글/툴바(색 스와치·실행취소·전체지우기)·밝은 캔버스가 다크 인룸 위에 잘 보이고, 그린 획이 양쪽에 나타나며, 토글이 리액션 바와 안 겹치는지 확인. 어긋나면 theme.css 폴리시.

- [ ] **Step 4: 검증 문서 + 커밋**

`docs/superpowers/verification/2026-06-25-whiteboard-verification.md`에 절차·결과·콘솔에러·스크린샷 요약 기록.
```bash
git add docs/superpowers/verification/2026-06-25-whiteboard-verification.md web/src/
git commit -m "test(whiteboard): 비주얼/E2E 검증 + 폴리시"
```

---

## Self-Review (작성자 점검)

- **스펙 커버리지**: element 모델/이벤트/검증/공존(T1) · 캔버스 렌더·드로잉·정규화 좌표(T2) · 데이터채널 송수신·스냅샷·토글·툴바·마운트·스타일(T3) · 검증(T4). 스펙 전 항목 매핑.
- **플레이스홀더**: whiteboard.ts/test, WhiteboardCanvas, Whiteboard, theme.css, MeetingRoom edit 전부 완전한 코드. T4는 검증 절차.
- **타입 일관성**: `Element`/`Point`/`WB_COLORS`/빌더/`applyWhiteboardEvent` 시그니처가 T1 정의와 T2·T3 사용처 일치. `WhiteboardCanvas` props(T2)와 T3 사용 일치. `Whiteboard()` props 없음 — T3 정의와 MeetingRoom 사용 일치.
- **검증 방식**: T1 진짜 TDD(순수). T2 빌드. T3 빌드+기존테스트. T4 Playwright 육안 — 플랜 상단 명시. 그리기 픽셀 단언 대신 흐름+콘솔로 검증(정직).
- **위험**: 스냅샷 레이스(마운트 직후 그림) — v1 한계로 명시. 중복 스냅샷 응답 — 첫 응답만 적용으로 무해.
