# UI/UX 리디자인 + 로고 (Daylight) 구현 플랜

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** super-meeting 프론트에 Daylight 브랜드(밝은 블루)·로고·디자인 토큰을 도입하고, 앱 셸을 라이트로 재디자인하며 인룸은 다크+브랜드 블루로 통일한다.

**Architecture:** 신규 `theme.css`(CSS 토큰 + @font-face + 컴포넌트 클래스)와 `Logo` 컴포넌트를 기반으로, 각 페이지의 **로직/라우팅/API는 그대로 두고 마크업·스타일만** 디자인 시스템 클래스로 교체한다. 인룸(LiveKit `<VideoConference>` 다크 유지)은 커스텀 패널의 하드코딩 색을 브랜드 토큰으로 치환한다.

**Tech Stack:** React 19 + TypeScript + Vite, @livekit/components-react(불변), Pretendard(자체 woff2), CSS 변수.

## Global Constraints

- 색/타이포는 모두 `theme.css`의 토큰에서 파생. 하드코딩 hex 신규 추가 금지(기존 인룸은 토큰으로 치환).
- 핵심 토큰(verbatim): `--bg #F6F8FB` · `--surface #FFFFFF` · `--text #0F1A2B` · `--text-muted #5B6B80` · `--border #E4E9F1` · `--accent #2563EB` · `--accent-hover #1D4FD7` · `--accent-bg #E3ECFD` · `--danger #DC2626` · `--rec #E5484D` · `--room-bg #0E1116` · `--room-surface #11161D` · `--room-border #1E2733` · `--room-text #E7ECF3` · `--radius 12px` · `--radius-sm 8px` · `--shadow 0 14px 30px rgba(31,52,90,.10)`.
- 폰트 스택: `"Pretendard", system-ui, "Segoe UI", Roboto, sans-serif`. 외부 CDN 금지(자체 호스팅).
- **기능·라우팅·API·상태머신·핸들러 불변.** 순수 시각/마크업 변경. 기존 vitest 20개는 계속 통과해야 한다.
- 앱 셸은 라이트 단일(다크모드 토글 없음). 인룸은 항상 다크(`--room-*`).
- 로고 워드마크 `super meeting`, 타이틀 `super meeting`, `<html lang="ko">`.
- 커밋 트레일러: `Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>`

## 시각 작업의 검증 방식 (TDD 대체)

순수 시각/CSS 변경은 의미 있는 "실패하는 단위 테스트"를 쓰기 어렵다. 따라서 각 태스크의 검증은: **(1) `npm run build`(tsc+vite) 성공, (2) 기존 `npm test` 20개 통과, (3) 마지막 태스크에서 Playwright 스크린샷 캡처 후 육안 확인.** 신규 단위 테스트는 추가하지 않는다(RTL 미설치, 로직 변경 없음). 이는 의도된 결정이다.

## 파일 구조

- **신규**: `web/src/theme.css`(토큰+@font-face+컴포넌트 클래스), `web/src/components/Logo.tsx`, `web/public/favicon.svg`, `web/src/assets/fonts/PretendardVariable.woff2`.
- **수정**: `web/src/main.tsx`(theme.css import), `web/index.html`(title/lang/favicon), `web/src/index.css`(템플릿 잔재 제거), `web/src/App.css`(잔재 제거), `LoginPage.tsx`·`LandingPage.tsx`·`RoomPage.tsx`(라이트 재디자인), `MeetingRoom.tsx`·`ChatPanel.tsx`·`RecordingControls.tsx`(다크+브랜드 토큰 치환).
- **불변**: `api.ts`·`chat.ts`·`recording.ts`·`App.tsx`·모든 백엔드.

---

### Task 1: 디자인 파운데이션 (theme.css + 폰트 + 글로벌 정리)

**Files:**
- Create: `web/src/theme.css`, `web/src/assets/fonts/PretendardVariable.woff2`
- Modify: `web/src/main.tsx`, `web/index.html`, `web/src/index.css`, `web/src/App.css`

**Interfaces:**
- Produces: CSS 토큰(:root)과 컴포넌트 클래스 `.app-shell` `.card` `.btn` `.btn-primary` `.btn-danger` `.input` `.field` `.field label` `.brand` `.topbar` `.muted` `.error` `.code` `.link` `.section-title`. 이후 모든 태스크가 이 클래스를 사용한다.

- [ ] **Step 1: Pretendard woff2 다운로드 + 커밋**

```bash
mkdir -p web/src/assets/fonts
curl -fsSL -o web/src/assets/fonts/PretendardVariable.woff2 \
  https://cdn.jsdelivr.net/gh/orioncactus/pretendard@v1.3.9/dist/web/variable/woff2/PretendardVariable.woff2
ls -la web/src/assets/fonts/PretendardVariable.woff2   # 비어있지 않은지 확인(>1MB)
```
(네트워크 실패 시: https://github.com/orioncactus/pretendard/releases 에서 `Pretendard-1.3.9.zip` 내 `public/variable/PretendardVariable.woff2` 사용.)

- [ ] **Step 2: `web/src/theme.css` 작성**

```css
@font-face {
  font-family: "Pretendard";
  font-weight: 400 800;
  font-style: normal;
  font-display: swap;
  src: url("./assets/fonts/PretendardVariable.woff2") format("woff2-variations");
}

:root {
  --bg: #F6F8FB;
  --surface: #FFFFFF;
  --text: #0F1A2B;
  --text-muted: #5B6B80;
  --border: #E4E9F1;
  --accent: #2563EB;
  --accent-hover: #1D4FD7;
  --accent-bg: #E3ECFD;
  --danger: #DC2626;
  --rec: #E5484D;
  --room-bg: #0E1116;
  --room-surface: #11161D;
  --room-border: #1E2733;
  --room-text: #E7ECF3;
  --radius: 12px;
  --radius-sm: 8px;
  --shadow: 0 14px 30px rgba(31, 52, 90, 0.10);
  --font: "Pretendard", system-ui, "Segoe UI", Roboto, sans-serif;
}

* { box-sizing: border-box; }
html, body, #root { height: 100%; }
body {
  margin: 0;
  background: var(--bg);
  color: var(--text);
  font-family: var(--font);
  font-size: 15px;
  line-height: 1.5;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
}
#root { min-height: 100svh; display: flex; flex-direction: column; }

/* 중앙 카드 셸 (로그인/입장/없음/나감) */
.app-shell {
  flex: 1;
  display: grid;
  place-items: center;
  padding: 24px;
}
.card {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  box-shadow: var(--shadow);
  padding: 28px;
}
.app-shell .card { width: 100%; max-width: 380px; }

/* 상단바 (랜딩) */
.topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 24px;
  border-bottom: 1px solid var(--border);
  background: var(--surface);
}

/* 폼 요소 */
.field { display: grid; gap: 6px; margin-bottom: 14px; }
.field label { font-size: 13px; color: var(--text-muted); font-weight: 600; }
.input {
  width: 100%;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  color: var(--text);
  padding: 10px 12px;
  font: inherit;
}
.input:focus-visible { outline: 2px solid var(--accent); outline-offset: 1px; border-color: var(--accent); }

.btn {
  appearance: none;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
  border-radius: var(--radius-sm);
  padding: 10px 16px;
  font: inherit;
  font-weight: 600;
  cursor: pointer;
}
.btn:hover { background: #f0f3f8; }
.btn:disabled { opacity: 0.55; cursor: not-allowed; }
.btn-primary { background: var(--accent); border-color: var(--accent); color: #fff; }
.btn-primary:hover { background: var(--accent-hover); border-color: var(--accent-hover); }
.btn-danger { background: var(--danger); border-color: var(--danger); color: #fff; }

.brand { display: flex; align-items: center; gap: 10px; }
.muted { color: var(--text-muted); }
.error { color: var(--danger); font-size: 14px; margin: 4px 0 0; }
.link { color: var(--accent); text-decoration: none; font-weight: 600; }
.link:hover { text-decoration: underline; }
.code { font-family: ui-monospace, "SF Mono", Menlo, Consolas, monospace; color: var(--accent); letter-spacing: 0.02em; }
.section-title { font-size: 16px; font-weight: 700; margin: 0 0 12px; }

@media (prefers-reduced-motion: reduce) { * { animation: none !important; } }
```

- [ ] **Step 3: `main.tsx`에서 theme.css import**

`web/src/main.tsx`의 `import './index.css'` 를 `import './theme.css'` 로 교체.

- [ ] **Step 4: `index.css` / `App.css` 템플릿 잔재 제거**

`web/src/index.css` 전체 내용을 비우고 다음 한 줄만 남긴다(혹은 파일 삭제 후 import 제거 — Step 3에서 이미 theme.css로 교체했으므로 삭제 가능):
```css
/* 템플릿 잔재 제거됨 — 글로벌 스타일은 theme.css 참조 */
```
`web/src/App.css`는 어디서도 import 안 되면 그대로 두되, 만약 `App.tsx`가 import한다면 그 import를 제거(현재 App.tsx는 import 안 함).

- [ ] **Step 5: `index.html` 갱신**

`web/index.html`: `<html lang="en">` → `<html lang="ko">`, `<title>web</title>` → `<title>super meeting</title>`, favicon `<link>` href를 `/favicon.svg`로(아래 Step 6에서 생성).

- [ ] **Step 6: `web/public/favicon.svg` 생성 (브랜드 마크)**

```svg
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 40 40">
  <rect width="40" height="40" rx="9" fill="#F6F8FB"/>
  <rect x="7" y="10" width="19" height="19" rx="6" fill="#2563EB"/>
  <rect x="15" y="14" width="19" height="19" rx="6" fill="none" stroke="#2563EB" stroke-width="2.6"/>
</svg>
```

- [ ] **Step 7: 빌드 + 테스트**

Run: `cd web && npm run build && npm test`
Expected: tsc/vite 빌드 성공(폰트 import 해상), 기존 20 테스트 PASS. 앱이 새 배경/폰트로 뜨고 템플릿 협소 레이아웃이 사라짐(이 시점엔 페이지가 아직 구 마크업이라 일부 못생겨도 정상 — 다음 태스크에서 교체).

- [ ] **Step 8: 커밋**

```bash
git add web/src/theme.css web/src/assets/fonts/ web/public/favicon.svg web/src/main.tsx web/index.html web/src/index.css
git commit -m "feat(ui): Daylight 디자인 토큰 + Pretendard + 글로벌 정리"
```

---

### Task 2: Logo 컴포넌트

**Files:**
- Create: `web/src/components/Logo.tsx`

**Interfaces:**
- Produces: `export function Logo({ size = 28, variant = "full" }: { size?: number; variant?: "full" | "mark" }): JSX.Element`. `full`=마크+워드마크, `mark`=마크만. 마크 색은 `var(--accent)`, 워드마크는 `currentColor`(부모 색 상속 → 라이트/다크 양쪽 동작).

- [ ] **Step 1: `web/src/components/Logo.tsx` 작성**

```tsx
type Props = { size?: number; variant?: "full" | "mark" };

export function Logo({ size = 28, variant = "full" }: Props) {
  const mark = (
    <svg width={size} height={size} viewBox="0 0 40 40" aria-hidden="true" style={{ flexShrink: 0 }}>
      <rect x="7" y="10" width="19" height="19" rx="6" fill="var(--accent)" />
      <rect x="15" y="14" width="19" height="19" rx="6" fill="none" stroke="var(--accent)" strokeWidth="2.6" />
    </svg>
  );
  if (variant === "mark") return mark;
  return (
    <span className="brand" aria-label="super meeting">
      {mark}
      <span style={{ fontSize: size * 0.64, fontWeight: 700, letterSpacing: "-0.01em", color: "currentColor" }}>
        super meeting
      </span>
    </span>
  );
}
```

- [ ] **Step 2: 빌드**

Run: `cd web && npm run build`
Expected: 성공(미사용 경고 없이 컴파일 — 아직 import처는 없지만 export만으로 빌드 OK).

- [ ] **Step 3: 커밋**

```bash
git add web/src/components/Logo.tsx
git commit -m "feat(ui): Logo 컴포넌트(브랜드 마크+워드마크)"
```

---

### Task 3: LoginPage 라이트 재디자인

**Files:**
- Modify: `web/src/LoginPage.tsx`

**Interfaces:**
- Consumes: theme 클래스(`.app-shell`/`.card`/`.field`/`.input`/`.btn-primary`/`.error`/`.muted`), `Logo`(Task 2), 기존 `login`(api). **상태/핸들러(handleSubmit, navigate, localStorage) 불변.**

- [ ] **Step 1: 마크업 교체 (로직 보존)**

기존 `LoginPage.tsx`의 useState/handleSubmit/navigate 로직은 **그대로 두고**, `return (...)`의 JSX만 아래로 교체:

```tsx
return (
  <div className="app-shell">
    <form className="card" onSubmit={handleSubmit} style={{ display: "grid", gap: 4 }}>
      <div style={{ display: "grid", placeItems: "center", marginBottom: 18 }}>
        <Logo size={32} />
        <p className="muted" style={{ margin: "10px 0 0", fontSize: 14 }}>사내 화상회의</p>
      </div>
      <div className="field">
        <label htmlFor="u">사용자명</label>
        <input id="u" className="input" placeholder="사용자명" value={username}
          onChange={(e) => setUsername(e.target.value)} required />
      </div>
      <div className="field">
        <label htmlFor="p">비밀번호</label>
        <input id="p" className="input" type="password" placeholder="비밀번호" value={password}
          onChange={(e) => setPassword(e.target.value)} required />
      </div>
      <button className="btn btn-primary" type="submit" disabled={loading} style={{ marginTop: 4 }}>
        {loading ? "로그인 중…" : "로그인"}
      </button>
      {error && <p className="error">{error}</p>}
    </form>
  </div>
);
```
상단에 `import { Logo } from "./components/Logo";` 추가.

- [ ] **Step 2: 빌드 + 테스트**

Run: `cd web && npm run build && npm test`
Expected: 성공, 20 테스트 통과.

- [ ] **Step 3: 커밋**

```bash
git add web/src/LoginPage.tsx
git commit -m "feat(ui): 로그인 페이지 Daylight 재디자인"
```

---

### Task 4: LandingPage 라이트 재디자인

**Files:**
- Modify: `web/src/LandingPage.tsx`

**Interfaces:**
- Consumes: theme 클래스(`.topbar`/`.card`/`.section-title`/`.field`/`.input`/`.btn`/`.btn-primary`/`.code`/`.link`/`.muted`/`.error`), `Logo`. **모든 핸들러(handleCreate, handleJoin, handleLogout, parseRoomId, useEffect listMeetings) 및 상태 불변.**

- [ ] **Step 1: 마크업 교체 (로직 보존)**

`LandingPage.tsx`의 로직(상태·핸들러·effect)은 **그대로 두고** JSX만 교체. 구조:
- 최상단: `<div>` 컨테이너. 그 안에 `<header className="topbar">`(좌: `<Logo size={26} />`, 우: `<button className="btn" onClick={handleLogout}>로그아웃</button>`).
- 본문: `<main style={{ maxWidth: 720, margin: "0 auto", padding: "32px 24px", display: "grid", gap: 24, width: "100%" }}>`. 그 안에 3개 `<section className="card">`:
  1. **회의 만들기**: `<h2 className="section-title">회의 만들기</h2>` + `<form onSubmit={handleCreate} style={{ display:"flex", gap:8 }}>` → `<input className="input" placeholder="제목 (선택)" .../>` + `<button className="btn btn-primary" type="submit" disabled={creating}>만들기</button>`. 생성 후 `shareLink &&`: `<p className="muted" style={{marginTop:10}}>공유 링크: <a className="link code" href={shareLink}>{shareLink}</a></p>`. `createError &&` → `<p className="error">`.
  2. **참가**: `<h2 className="section-title">참가</h2>` + `<form onSubmit={handleJoin} style={{ display:"flex", gap:8 }}>` → `<input className="input" placeholder="회의 ID 또는 링크" .../>` + `<button className="btn" type="submit">참가</button>`.
  3. **내 기록**: `<h2 className="section-title">내 기록</h2>` + 리스트. 각 항목 `<div style={{ display:"flex", alignItems:"center", gap:12, padding:"10px 0", borderBottom:"1px solid var(--border)" }}>`: `<b>{m.title || "(제목 없음)"}</b>` + `<span className="code">{m.id}</span>` + `<span className="muted" style={{fontSize:13}}>{m.createdAt && new Date(m.createdAt).toLocaleString("ko-KR")}</span>` + `<button className="btn" style={{marginLeft:"auto"}} onClick={() => navigate(\`/room/${m.id}\`)}>열기</button>`. 비었으면 `<p className="muted">회의가 없습니다.</p>`.

기존 state 변수명(`title`, `shareLink`, `createError`, `creating`, `meetings`, `joinInput` 등)과 핸들러를 그대로 연결한다(현재 파일의 정확한 이름을 읽어 사용). `import { Logo } from "./components/Logo";` 추가.

- [ ] **Step 2: 빌드 + 테스트**

Run: `cd web && npm run build && npm test`
Expected: 성공, 20 테스트 통과.

- [ ] **Step 3: 커밋**

```bash
git add web/src/LandingPage.tsx
git commit -m "feat(ui): 랜딩 페이지 Daylight 재디자인"
```

---

### Task 5: RoomPage 상태 화면 라이트 재디자인

**Files:**
- Modify: `web/src/RoomPage.tsx`

**Interfaces:**
- Consumes: theme 클래스(`.app-shell`/`.card`/`.field`/`.input`/`.btn-primary`/`.btn`/`.link`/`.muted`/`.error`), `Logo`. **discriminated-union 상태머신·effect·핸들러·submittingRef·unmountedRef 전부 불변.** in-room phase는 `MeetingRoom`을 그대로 렌더(Task 6에서 인룸 스타일 처리).

- [ ] **Step 1: 비-인룸 상태 마크업 교체 (로직 보존)**

RoomPage의 상태머신/핸들러는 **그대로 두고**, 각 phase가 렌더하는 JSX만 디자인 시스템으로 교체:
- **checking / loading-token**: `<div className="app-shell"><div className="card" style={{textAlign:"center"}}><Logo size={30}/><p className="muted" style={{marginTop:12}}>연결 중…</p></div></div>`
- **notfound**: `<div className="app-shell"><div className="card" style={{textAlign:"center"}}><Logo size={30}/><p style={{margin:"14px 0 8px"}}>회의를 찾을 수 없습니다.</p><a className="link" href="/">홈으로 돌아가기</a></div></div>`
- **token-error**: notfound와 동일 패턴, 메시지 `state.error || "입장에 실패했습니다."` + 홈 링크.
- **guest-form**: `<div className="app-shell"><form className="card" onSubmit={...}><div style={{display:"grid",placeItems:"center",marginBottom:16}}><Logo size={30}/>{state.meeting?.title && <p className="muted" style={{marginTop:10}}>{state.meeting.title}</p>}</div><div className="field"><label htmlFor="g">이름</label><input id="g" className="input" placeholder="이름을 입력하세요" value={guestName} onChange={...}/></div><button className="btn btn-primary" type="submit" disabled={!guestName.trim() || !!state.submitting}>입장</button></form></div>` (기존 핸들러/상태명 그대로 연결).
- **guest-left**: `<div className="app-shell"><div className="card" style={{textAlign:"center"}}><Logo size={30}/><p style={{margin:"14px 0 12px"}}>회의에서 나갔습니다.</p><button className="btn" onClick={...다시 입장 핸들러...}>다시 입장하기</button></div></div>`
- **in-room**: 기존대로 `<MeetingRoom .../>` 렌더(변경 없음).

`import { Logo } from "./components/Logo";` 추가. 기존 `guestName` 등 상태/핸들러 정확한 이름은 현재 파일을 읽어 연결.

- [ ] **Step 2: 빌드 + 테스트**

Run: `cd web && npm run build && npm test`
Expected: 성공, 20 테스트 통과.

- [ ] **Step 3: 커밋**

```bash
git add web/src/RoomPage.tsx
git commit -m "feat(ui): /room 상태 화면 Daylight 재디자인"
```

---

### Task 6: 인룸 다크 + 브랜드 블루 통일

**Files:**
- Modify: `web/src/MeetingRoom.tsx`, `web/src/ChatPanel.tsx`, `web/src/RecordingControls.tsx`

**Interfaces:**
- Consumes: `--room-*`/`--accent`/`--rec` 토큰(Task 1). **모든 로직·RoomOptions(adaptiveStream 등)·데이터채널·핸들러 불변.** 색 리터럴만 토큰으로 치환.

- [ ] **Step 1: MeetingRoom — LiveKit 액센트 변수 오버라이드**

`MeetingRoom.tsx`의 `<LiveKitRoom ... style={{ height:"100vh", display:"flex" }}>` 에 LiveKit CSS 변수 오버라이드를 추가해 컨트롤바 CTA를 브랜드 블루로:
```tsx
style={{
  height: "100vh",
  display: "flex",
  // LiveKit 컨트롤 액센트를 브랜드 블루로
  ["--lk-accent-bg" as string]: "var(--accent)",
  ["--lk-accent-fg" as string]: "#ffffff",
}}
```
`data-lk-theme="default"`(다크)·`options={roomOptions}`·구조는 유지.

- [ ] **Step 2: ChatPanel — 하드코딩 색 → 토큰 치환**

`ChatPanel.tsx`의 인라인 스타일 색 리터럴을 일괄 치환(레이아웃/로직 불변):
- `#1e1f22` → `var(--room-surface)` (패널 배경)
- `#dcddde` → `var(--room-text)` (본문 텍스트)
- `#3b3d44` / `#2b2d31` → `var(--room-border)` (경계)
- `#383a40` → `var(--room-bg)` (입력 배경)
- `#5865f2` (전송 버튼 배경, 편집 인풋 border, 멘션 색, 리액션 활성 배경/보더) → `var(--accent)`. 멘션 `color:#5865f2` → `var(--accent)`. 리액션 활성 `#5865f233` → `var(--accent-bg)`.
- `#ed4245`(삭제 버튼) → `var(--danger)`.
- `#fff`(보낸이 이름)·`#72767d`(타임스탬프/보조) 는 가독성 위해 각각 `var(--room-text)` / `#8b95a4`(보조)로.

- [ ] **Step 3: RecordingControls — 하드코딩 색 → 토큰 치환**

`RecordingControls.tsx` 동일 원칙:
- `#1e1f22` → `var(--room-surface)`, `#dcddde` → `var(--room-text)`, `#3b3d44`/`#2b2d31` → `var(--room-border)`.
- `#5865f2`("녹화 시작" 버튼) → `var(--accent)`.
- `#ed4245`("녹화 중지" 버튼, 녹화중 인디케이터 점·텍스트) → `var(--rec)`.
- 상태색은 유지(완료 `#57f287`, 실패 `#faa81a`)하되 보조 `#72767d` → `#8b95a4`.
- 재생/새탭 버튼 배경 `#2b2d31`/border `#3b3d44` → `var(--room-bg)`/`var(--room-border)`.

- [ ] **Step 4: 빌드 + 테스트**

Run: `cd web && npm run build && npm test`
Expected: 성공, 20 테스트 통과.

- [ ] **Step 5: 커밋**

```bash
git add web/src/MeetingRoom.tsx web/src/ChatPanel.tsx web/src/RecordingControls.tsx
git commit -m "feat(ui): 인룸 패널 브랜드 토큰(다크+블루) 통일"
```

---

### Task 7: 비주얼 검증 + 폴리시

**Files:**
- Create: `docs/superpowers/verification/2026-06-24-ui-redesign-verification.md`
- (필요 시) Modify: 위 페이지/패널 중 폴리시 대상

**Interfaces:**
- Consumes: 실행 중인 dev 스택(cp-server :8080, Vite :5173) + Playwright(스크래치패드 하니스).

- [ ] **Step 1: dev 스택 확인/기동**

cp-server(:8080)·Vite(:5173)·docker compose가 떠 있는지 확인. 없으면 기동(`deploy/dev` compose + control-plane + `cd web && npm run dev`). 회의 1건 생성해 id 확보.

- [ ] **Step 2: Playwright 스크린샷 캡처**

스크래치패드의 데모 하니스(`demo.mjs`/`smoke-adaptive.mjs` 패턴, `channel:"chrome"` + fake media + `clipboard-write` 권한)로 캡처:
- `/login`, 로그인 후 `/` (랜딩), 회의 만들기 → 인룸(호스트), 게스트 `/room/{id}` 이름입장 화면, 게스트 인룸, `/room/no-such` (없음).

- [ ] **Step 3: 육안 확인 (체크리스트)**

각 스크린샷에서 확인: (1) 로고 표시, (2) Daylight 라이트 배경(#F6F8FB)+블루 액센트, (3) 템플릿 협소 중앙정렬 레이아웃 제거됨, (4) 인룸은 다크+블루 컨트롤/패널, (5) Pretendard 적용(한글 렌더), (6) 콘솔 severe 에러 0. 어긋난 부분은 해당 파일을 폴리시(간격/정렬/색).

- [ ] **Step 4: 검증 문서 작성 + 커밋**

`docs/superpowers/verification/2026-06-24-ui-redesign-verification.md`에 캡처 절차·체크리스트 결과·발견/수정 사항 기록.
```bash
git add docs/superpowers/verification/2026-06-24-ui-redesign-verification.md web/src/
git commit -m "test(ui): Daylight 리디자인 비주얼 검증 + 폴리시"
```

---

## Self-Review (작성자 점검)

- **스펙 커버리지**: 토큰(T1)·폰트(T1)·로고/파비콘/index.html(T1,T2)·앱셸 정리(T1)·Login(T3)·Landing(T4)·Room 상태(T5)·인룸 다크+블루(T6)·검증(T7) — 스펙 5장 전 항목 매핑됨.
- **플레이스홀더**: theme.css·Logo·favicon은 완전한 코드 제공. 페이지는 "로직 보존 + 아래 마크업으로 교체" + 구체 클래스/구조 제시(현재 파일의 정확한 상태명은 구현자가 읽어 연결 — 로직 불변 원칙).
- **타입 일관성**: `Logo({size,variant})` 시그니처가 T2 정의와 T3~T5 사용처 일치. 토큰명 Global Constraints와 theme.css 일치.
- **검증 방식**: 시각 작업이라 신규 단위테스트 없이 build+기존테스트+스크린샷 — 플랜 상단에 명시.
