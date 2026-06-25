# 인룸 이모지 리액션 구현 플랜

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 회의 중 이모지 버튼을 누르면 모두의 영상 화면 위로 이모지가 떠오르며 보낸 사람 이름이 표시되는 인룸 리액션을 추가한다.

**Architecture:** 클라이언트 전용. 순수 모듈 `reactions.ts`(직렬화/검증) + `ReactionsOverlay` 컴포넌트가 LiveKit 데이터 채널로 직접 송수신한다. 백엔드 변경·영속화 없음. `MeetingRoom`의 영상 스테이지 위에 오버레이를 얹는다.

**Tech Stack:** React 19 + TS + Vite, `@livekit/components-react`의 `useDataChannel`, vitest.

## Global Constraints

- 클라이언트가 데이터 채널로 직접 broadcast(채팅처럼 REST→백엔드 경유 안 함). 영속화 없음.
- 이벤트 모양(verbatim): `{ type: "reaction", data: { emoji, sender } }` — camelCase, 기존 `{type,data}` 규약 계승. **topic 없이** publish(기존 이벤트와 동일하게 모든 `useDataChannel` 구독자가 받고 각자 필터).
- 이모지 화이트리스트(verbatim): `["👍","❤️","😂","🎉","😮","👏"]`. 화이트리스트 밖 이모지는 거부.
- 데이터채널 공존: chat `applyEvent`는 dataless/모르는 type 무시, recording은 `recording.` 프리픽스만 처리, 리액션은 `type==="reaction"`만 처리 — 충돌 없음.
- 기존 기능/로직/라우팅/`roomOptions`(adaptiveStream 등)/백엔드 불변. 색/모서리는 브랜드 토큰(`--accent`/`--room-border` 등).
- `prefers-reduced-motion` 대응. 기존 vitest는 계속 통과.
- 커밋 트레일러: `Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>`

## 파일 구조

- **신규** `web/src/reactions.ts` — 순수: `REACTION_EMOJIS`, `ReactionEvent`, `buildReaction`, `parseReaction`. (단위테스트 대상)
- **신규** `web/src/reactions.test.ts` — vitest.
- **신규** `web/src/ReactionsOverlay.tsx` — 트리거 바 + 플로팅 렌더 + 데이터채널 송수신.
- **수정** `web/src/theme.css` — 오버레이/플로팅/바 스타일 + keyframes.
- **수정** `web/src/MeetingRoom.tsx` — 영상 스테이지 div를 `position:relative`로 하고 `<ReactionsOverlay identity={identity} />` 마운트.
- **수정** `docs/superpowers/verification/2026-06-25-emoji-reactions-verification.md` (Task 3, 신규).

---

### Task 1: reactions.ts 순수 모듈 (TDD)

**Files:**
- Create: `web/src/reactions.ts`, `web/src/reactions.test.ts`

**Interfaces:**
- Produces: `REACTION_EMOJIS: readonly string[]`; `type ReactionEvent = { type: "reaction"; data: { emoji: string; sender: string } }`; `buildReaction(emoji: string, sender: string): ReactionEvent`; `parseReaction(raw: unknown): { emoji: string; sender: string } | null`.

- [ ] **Step 1: 실패 테스트 작성** — `web/src/reactions.test.ts`

```ts
import { describe, it, expect } from "vitest";
import { REACTION_EMOJIS, buildReaction, parseReaction } from "./reactions";

describe("reactions", () => {
  it("buildReaction shapes a reaction event", () => {
    expect(buildReaction("👍", "alice")).toEqual({ type: "reaction", data: { emoji: "👍", sender: "alice" } });
  });
  it("parseReaction accepts a valid reaction", () => {
    expect(parseReaction({ type: "reaction", data: { emoji: "❤️", sender: "bob" } })).toEqual({ emoji: "❤️", sender: "bob" });
  });
  it("parseReaction rejects emoji outside the whitelist", () => {
    expect(parseReaction({ type: "reaction", data: { emoji: "💩", sender: "bob" } })).toBeNull();
  });
  it("parseReaction ignores non-reaction event types", () => {
    expect(parseReaction({ type: "message.created", data: { emoji: "👍", sender: "bob" } })).toBeNull();
    expect(parseReaction({ type: "recording.started", data: {} })).toBeNull();
  });
  it("parseReaction ignores malformed payloads", () => {
    expect(parseReaction(null)).toBeNull();
    expect(parseReaction("nope")).toBeNull();
    expect(parseReaction({ type: "reaction" })).toBeNull();
    expect(parseReaction({ type: "reaction", data: { emoji: "👍" } })).toBeNull();
    expect(parseReaction({ type: "reaction", data: { emoji: 5, sender: "x" } })).toBeNull();
  });
  it("whitelist has the 6 expected emojis", () => {
    expect(REACTION_EMOJIS).toEqual(["👍", "❤️", "😂", "🎉", "😮", "👏"]);
  });
});
```

- [ ] **Step 2: 실패 확인**

Run: `cd web && npm test -- reactions`
Expected: FAIL ("./reactions" 모듈/함수 미정의).

- [ ] **Step 3: 구현** — `web/src/reactions.ts`

```ts
export const REACTION_EMOJIS = ["👍", "❤️", "😂", "🎉", "😮", "👏"] as const;

export type ReactionEvent = {
  type: "reaction";
  data: { emoji: string; sender: string };
};

export function buildReaction(emoji: string, sender: string): ReactionEvent {
  return { type: "reaction", data: { emoji, sender } };
}

/** Returns the reaction payload if `raw` is a valid reaction event, else null. */
export function parseReaction(raw: unknown): { emoji: string; sender: string } | null {
  if (!raw || typeof raw !== "object") return null;
  const { type, data } = raw as { type?: unknown; data?: unknown };
  if (type !== "reaction" || !data || typeof data !== "object") return null;
  const { emoji, sender } = data as { emoji?: unknown; sender?: unknown };
  if (typeof emoji !== "string" || typeof sender !== "string") return null;
  if (!(REACTION_EMOJIS as readonly string[]).includes(emoji)) return null;
  return { emoji, sender };
}
```

- [ ] **Step 4: 통과 확인**

Run: `cd web && npm test -- reactions`
Expected: PASS (6 it).

- [ ] **Step 5: 전체 테스트(회귀 없음)**

Run: `cd web && npm test`
Expected: 기존 20 + 신규 6 = 26 PASS.

- [ ] **Step 6: 커밋**

```bash
git add web/src/reactions.ts web/src/reactions.test.ts
git commit -m "feat(reactions): 리액션 이벤트 직렬화/검증 순수 모듈 + 테스트"
```

---

### Task 2: ReactionsOverlay 컴포넌트 + MeetingRoom 마운트 + 스타일

**Files:**
- Create: `web/src/ReactionsOverlay.tsx`
- Modify: `web/src/theme.css`, `web/src/MeetingRoom.tsx`

**Interfaces:**
- Consumes: Task 1의 `REACTION_EMOJIS`/`buildReaction`/`parseReaction`; `@livekit/components-react`의 `useDataChannel`.
- Produces: `export function ReactionsOverlay({ identity }: { identity: string }): JSX.Element`.

- [ ] **Step 1: ReactionsOverlay 구현** — `web/src/ReactionsOverlay.tsx`

```tsx
import { useCallback, useEffect, useRef, useState } from "react";
import { useDataChannel } from "@livekit/components-react";
import type { ReceivedDataMessage } from "@livekit/components-core";
import { REACTION_EMOJIS, buildReaction, parseReaction } from "./reactions";

const encoder = new TextEncoder();
const decoder = new TextDecoder();
const TTL_MS = 3000;

type FloatItem = { id: number; emoji: string; sender: string; x: number };

export function ReactionsOverlay({ identity }: { identity: string }) {
  const [items, setItems] = useState<FloatItem[]>([]);
  const nextId = useRef(0);
  const mounted = useRef(true);
  useEffect(() => () => { mounted.current = false; }, []);

  const spawn = useCallback((emoji: string, sender: string) => {
    const id = nextId.current++;
    const x = 10 + Math.random() * 80; // 10%~90% 가로 분산
    setItems((prev) => [...prev, { id, emoji, sender, x }]);
    setTimeout(() => {
      if (mounted.current) setItems((prev) => prev.filter((it) => it.id !== id));
    }, TTL_MS);
  }, []);

  const onMessage = useCallback((msg: ReceivedDataMessage) => {
    try {
      const parsed = parseReaction(JSON.parse(decoder.decode(msg.payload)));
      if (parsed) spawn(parsed.emoji, parsed.sender);
    } catch {
      /* 잘못된 payload 무시 */
    }
  }, [spawn]);

  const { send } = useDataChannel(onMessage);

  const react = useCallback((emoji: string) => {
    spawn(emoji, identity); // 본인 화면 즉시(LiveKit은 자기 publishData를 echo 안 함)
    try {
      send(encoder.encode(JSON.stringify(buildReaction(emoji, identity))), { reliable: true });
    } catch (err) {
      console.error("reaction send failed:", err);
    }
  }, [send, identity, spawn]);

  return (
    <div className="reactions-overlay">
      {items.map((it) => (
        <div key={it.id} className="reaction-float" style={{ left: `${it.x}%` }}>
          <span className="reaction-emoji">{it.emoji}</span>
          <span className="reaction-name">{it.sender}</span>
        </div>
      ))}
      <div className="reaction-bar" role="toolbar" aria-label="리액션">
        {REACTION_EMOJIS.map((e) => (
          <button key={e} type="button" className="reaction-btn" onClick={() => react(e)} aria-label={`${e} 리액션 보내기`}>
            {e}
          </button>
        ))}
      </div>
    </div>
  );
}
```

> 주의: `useDataChannel(onMessage)`는 `{ message, send }`를 반환한다(설치된 @livekit/components-react v2). `send(payload: Uint8Array, opts)`로 publish. 만약 설치 버전에서 `send`가 없으면 `useLocalParticipant()`의 `localParticipant.publishData(payload, { reliable: true })`로 대체(동일 동작). topic은 지정하지 않는다.

- [ ] **Step 2: theme.css에 스타일 추가** — `web/src/theme.css` 끝에 추가

```css
/* --- 인룸 이모지 리액션 --- */
.reactions-overlay { position: absolute; inset: 0; overflow: hidden; pointer-events: none; z-index: 5; }
.reaction-float {
  position: absolute; bottom: 92px;
  display: flex; flex-direction: column; align-items: center; gap: 2px;
  animation: reaction-rise 3s ease-out forwards;
}
.reaction-emoji { font-size: 40px; line-height: 1; }
.reaction-name { font-size: 12px; color: #fff; background: rgba(0, 0, 0, 0.45); padding: 1px 6px; border-radius: 6px; }
@keyframes reaction-rise {
  0% { opacity: 0; transform: translate(-50%, 20px) scale(0.6); }
  15% { opacity: 1; transform: translate(-50%, 0) scale(1); }
  100% { opacity: 0; transform: translate(-50%, -180px) scale(1); }
}
.reaction-bar {
  position: absolute; bottom: 88px; left: 50%; transform: translateX(-50%);
  display: flex; gap: 4px; padding: 6px 8px;
  background: rgba(17, 22, 29, 0.85); border: 1px solid var(--room-border);
  border-radius: 999px; pointer-events: auto;
}
.reaction-btn { background: transparent; border: none; cursor: pointer; font-size: 22px; line-height: 1; padding: 4px 6px; border-radius: 8px; }
.reaction-btn:hover { background: rgba(255, 255, 255, 0.1); }
.reaction-btn:focus-visible { outline: 2px solid var(--accent); outline-offset: 1px; }
@media (prefers-reduced-motion: reduce) {
  .reaction-float { animation: reaction-fade 3s linear forwards; }
  @keyframes reaction-fade { 0%, 80% { opacity: 1; transform: translateX(-50%); } 100% { opacity: 0; transform: translateX(-50%); } }
}
```

> `.reaction-float`는 `left: <x>%` 인라인 + transform의 `translateX(-50%)`로 중앙 기준 배치. 바/플로팅은 LiveKit 컨트롤바(스테이지 하단 ~70px) 위에 오도록 `bottom: ~88-92px`.

- [ ] **Step 3: MeetingRoom에 마운트** — `web/src/MeetingRoom.tsx`

영상 스테이지 div에 `position: relative` 추가하고 그 안에 오버레이를 렌더. 상단에 `import { ReactionsOverlay } from "./ReactionsOverlay";` 추가. 해당 div를 아래로 교체(나머지 `LiveKitRoom`/`options`/`ChatPanel`/`RecordingControls`는 그대로):

```tsx
      <div style={{ flex: 1, minWidth: 0, overflow: "hidden", position: "relative" }}>
        <VideoConference />
        <ReactionsOverlay identity={identity} />
      </div>
```

- [ ] **Step 4: 빌드 + 테스트**

Run: `cd web && npm run build && npm test`
Expected: 빌드 성공(타입체크 — `useDataChannel` 반환 `send` 타입 확인; 없으면 Step 1 주의의 대체 사용), 26 테스트 통과.

- [ ] **Step 5: 커밋**

```bash
git add web/src/ReactionsOverlay.tsx web/src/theme.css web/src/MeetingRoom.tsx
git commit -m "feat(reactions): 인룸 이모지 리액션 오버레이 + 마운트 + 스타일"
```

---

### Task 3: 비주얼/E2E 검증

**Files:**
- Create: `docs/superpowers/verification/2026-06-25-emoji-reactions-verification.md`

**Interfaces:**
- Consumes: 실행 중 dev 스택(cp-server :8080, Vite :5175, docker compose) + Playwright.

- [ ] **Step 1: dev 스택 기동 + 회의 생성**

docker compose start(또는 up), control-plane 기동(`AUTH_USERS="alice:wonderland,bob:builder"`), `cd web && npm run dev`(→:5175). 회의 1건 생성해 id 확보.

- [ ] **Step 2: Playwright 2-참가자 스모크**

스크래치패드 하니스(`channel:"chrome"` + fake media + clipboard-write 권한) 패턴으로:
- 호스트(localStorage identity=alice) `/room/{id}` 입장, 게스트 `/room/{id}` 이름입장.
- 한쪽에서 `.reaction-btn`(예: 👍) 클릭.
- 양쪽 페이지에서 `.reaction-bar` 렌더 확인, 클릭 직후 `.reaction-float` 존재(또는 캡처) 확인, 콘솔 severe 에러 0 확인. 스크린샷 캡처(리액션 표시 순간).

- [ ] **Step 3: 육안 확인**

스크린샷에서: 리액션 바가 영상 위(컨트롤바와 안 겹침)에 보이고, 클릭 시 이모지가 떠오르며 이름 라벨이 보이는지, 다크 인룸과 브랜드 톤에 맞는지 확인. 어긋나면 theme.css/오버레이 폴리시.

- [ ] **Step 4: 검증 문서 + 커밋**

`docs/superpowers/verification/2026-06-25-emoji-reactions-verification.md`에 절차·결과·콘솔에러·스크린샷 요약 기록.
```bash
git add docs/superpowers/verification/2026-06-25-emoji-reactions-verification.md web/src/
git commit -m "test(reactions): 이모지 리액션 비주얼/E2E 검증 + 폴리시"
```

---

## Self-Review (작성자 점검)

- **스펙 커버리지**: 순수 모듈+검증(T1) · 오버레이 송수신+UI+스타일+마운트(T2) · 데이터채널 공존(T1 parseReaction + 기존 필터) · 검증(T3). 스펙 전 항목 매핑.
- **플레이스홀더**: reactions.ts/test, ReactionsOverlay, CSS, MeetingRoom 수정 모두 완전한 코드 제공. T3는 검증(스크린샷 육안) 태스크라 코드 대신 절차.
- **타입 일관성**: `buildReaction`/`parseReaction`/`REACTION_EMOJIS`/`ReactionEvent` 시그니처가 T1 정의와 T2 사용처 일치. `ReactionsOverlay({identity})`가 T2 정의와 MeetingRoom 사용처 일치.
- **검증 방식**: T1은 진짜 TDD(순수 함수). T2는 빌드+기존테스트(컴포넌트/애니메이션은 시각). T3는 Playwright 육안 — 플랜 상단 명시.
- **위험**: `useDataChannel` 반환 `send` 가용성 — T2 Step1 주의에 대체(publishData) 명시.
