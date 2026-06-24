# 설계: UI/UX 리디자인 + 로고 (Daylight 브랜드)

작성일: 2026-06-24
선행: 기능(Phase 1~3 + 랜딩/게스트 + adaptiveStream) 안정화 완료. Phase 4 자막은 이 이후.

## 1. 개요

현재 프론트는 Vite 템플릿 스캐폴딩 그대로다: `index.css`에 템플릿 잔재(`#root { width:1126px; text-align:center; border-inline }`)가 레이아웃을 왜곡하고, 페이지는 산재한 인라인 스타일, 타이틀은 "web", 파비콘은 Vite 기본, 인룸은 LiveKit 기본 다크 테마. 브랜드/디자인 시스템이 없다.

이 작업은 **Daylight 브랜드**(밝은 블루·넉넉한 여백·신뢰감)를 도입한다. 로고/파비콘/디자인 토큰을 세우고, 앱 셸(로그인·랜딩·게스트 입장·없음·나감)을 라이트로 재디자인하며, 인룸(회의 중)은 영상 집중을 위해 다크를 유지하되 브랜드 블루 액센트로 통일한다. 기능·라우팅·API는 변경하지 않는다(순수 시각/구조 리팩터).

브랜드 방향은 시안 비교 후 **B · Daylight** 채택, 타이포는 **Pretendard 자체 번들**, 인룸은 **다크 유지**로 확정.

## 2. 디자인 토큰

`theme.css`의 `:root`에 정의. 모든 색/간격은 여기서 파생.

| 토큰 | 값 | 용도 |
|---|---|---|
| `--bg` | `#F6F8FB` | 앱 배경(라이트) |
| `--surface` | `#FFFFFF` | 카드/패널 |
| `--text` | `#0F1A2B` | 본문 |
| `--text-muted` | `#5B6B80` | 보조 텍스트 |
| `--border` | `#E4E9F1` | 경계선 |
| `--accent` | `#2563EB` | 브랜드 블루(CTA/링크) |
| `--accent-hover` | `#1D4FD7` | 호버 |
| `--accent-bg` | `#E3ECFD` | 블루 틴트 배경 |
| `--danger` | `#DC2626` | 에러 텍스트 |
| `--rec` | `#E5484D` | 녹화 인디케이터 점 |
| `--room-bg` | `#0E1116` | 인룸 다크 배경 |
| `--room-surface` | `#11161D` | 인룸 패널(채팅/녹화) |
| `--room-border` | `#1E2733` | 인룸 경계 |
| `--room-text` | `#E7ECF3` | 인룸 텍스트 |

기타: `--radius:12px`(카드)·`--radius-sm:8px`(인풋/버튼)·`--shadow:0 14px 30px rgba(31,52,90,.10)`. 간격 스케일 4/8/12/16/24/32px.

> 이번 라운드는 **라이트 단일**(앱 셸). 다크모드 토글은 스코프 밖. 인룸 다크는 별도 `--room-*` 토큰으로 처리(시스템 다크모드와 무관하게 항상 다크).

## 3. 타이포그래피

- **Pretendard**(OFL) woff2를 공식 릴리스에서 받아 `web/src/assets/fonts/`에 커밋, `@font-face`로 자체 호스팅(CDN 의존 없음). 최소 weight: 400/500/600/700/800.
- 스택: `font-family: "Pretendard", system-ui, "Segoe UI", Roboto, sans-serif;`
- 스케일: 본문 15px/1.5, 보조 13px, 제목 h1 28px·h2 20px(700), 로고 워드마크 700.
- 용량 관리: Variable 또는 subset 중 하나 선택(구현 시 결정) — 가능하면 woff2 1개 파일.

## 4. 로고 / 브랜드 자산

- **마크**: 겹친 둥근 영상 프레임 2개(앞=`--accent` 채움, 뒤=`--accent` 외곽선). "두 화면/사람이 만난다 = meeting" 함의. 인라인 SVG.
- **워드마크**: `super meeting`(소문자, 700).
- **컴포넌트**: `web/src/components/Logo.tsx` — `size?: number`, `variant?: "full" | "mark"`(기본 full=마크+워드마크). 색은 `currentColor`/토큰 사용해 라이트/다크 양쪽에서 동작.
- **파비콘**: `web/public/favicon.svg`(블루 마크). `index.html`에서 참조, 기본 vite 파비콘 제거.
- **index.html**: `<html lang="ko">`, `<title>super meeting</title>`.

## 5. 화면별 적용

### 5.1 글로벌 / 앱 셸
- `index.css` 템플릿 내용 제거 → `theme.css`로 대체(main.tsx import 변경). `#root`는 `min-height:100svh` 컨테이너로 정상화(width/ text-align/ border-inline 잔재 제거). App.css 잔재 제거.
- 컴포넌트 클래스(theme.css): `.app-shell`(중앙 카드 레이아웃), `.card`, `.btn`/`.btn-primary`, `.input`, `.field`(label+input), `.brand`(로고 래퍼), `.muted`, `.error`, `.code`(모노 회의코드), `.link`.

### 5.2 LoginPage (라이트)
중앙 `.app-shell` + `.card`: 로고(full) + 한 줄 태그라인 + username/비밀번호 `.field` + `.btn-primary`("로그인") + `.error`. 성공 시 기존 동작(localStorage `sm.identity` → `/`).

### 5.3 LandingPage (라이트)
- 상단바: 로고(full) + 우측 "로그아웃" `.btn`(secondary).
- `.card` 3개: **회의 만들기**(제목 input + `.btn-primary`, 생성 후 공유링크 `.code`+복사), **참가**(id/링크 input + `.btn`), **내 기록**(리스트: 제목/`.code`(회의코드)/생성일 + "열기" 링크).

### 5.4 RoomPage 상태들 (라이트)
- **게스트 이름입장**: 중앙 `.card` + 로고 + 회의 제목 + 이름 input + `.btn-primary`("입장").
- **없음**: 중앙 카드 + "회의를 찾을 수 없습니다" + "홈으로" `.link`.
- **나감(guest-left)**: 중앙 카드 + "회의에서 나갔습니다" + "다시 입장하기" `.btn`.
- 로딩/토큰 상태: 간단한 "연결 중…" 텍스트(카드 내).

### 5.5 인룸 (MeetingRoom — 다크 유지)
- LiveKit `<VideoConference>`는 `data-lk-theme="default"`(다크) 유지. RoomOptions(adaptiveStream 등) 불변.
- LiveKit CSS 변수 일부를 브랜드 블루로 오버라이드(예: `--lk-accent-bg`, `--lk-accent-fg`)해 컨트롤바 CTA가 브랜드와 일치.
- 우리 커스텀 패널 정돈(다크 서피스 `--room-*` + 블루 액센트):
  - `ChatPanel`: 다크 배경, 입력/전송 버튼 블루.
  - `RecordingControls`: "녹화 시작"=`--accent` 블루 버튼, 녹화중 인디케이터 점=`--rec` 레드, "녹화 목록" 정돈.
- 레이아웃(스테이지+우측 채팅+녹화 패널) 구조는 유지, 스타일만 토큰화.

## 6. 코드 구조 / 파일

- **신규**: `web/src/theme.css`(토큰+@font-face+컴포넌트 클래스), `web/src/components/Logo.tsx`, `web/public/favicon.svg`, `web/src/assets/fonts/*.woff2`.
- **수정**: `main.tsx`(import theme.css), `index.html`(title/lang/favicon), `LoginPage.tsx`·`LandingPage.tsx`·`RoomPage.tsx`·`MeetingRoom.tsx`·`ChatPanel.tsx`·`RecordingControls.tsx`(인라인 스타일 → 클래스/토큰), `index.css`(템플릿 잔재 제거 또는 theme.css로 대체)·`App.css`(잔재 제거).
- **불변**: `api.ts`, `chat.ts`, `recording.ts`, `App.tsx` 라우팅, 모든 백엔드. 페이지의 로직(상태머신·핸들러)은 유지하고 마크업/클래스만 교체.

## 7. 테스트 / 검증

- **단위(vitest)**: 기존 20개 유지(스타일/마크업 변경은 api/chat/recording 로직 테스트와 무관). 변경 후에도 통과해야 한다.
- **빌드**: `npm run build`(tsc + vite) 성공.
- **비주얼 스모크(Playwright, 데모 하니스 재사용)**: 로그인·랜딩·게스트 입장·인룸 스크린샷 캡처 → (1) 로고 표시, (2) 브랜드 블루 액센트, (3) 템플릿 잔재(중앙정렬 협소 레이아웃) 제거, (4) 인룸 다크+블루, (5) 콘솔 severe 에러 0 확인.
- **정직한 한계**: 시각적 완성도는 스크린샷을 직접 보고 판단(자동 단언 아님). 폰트 로드는 네트워크 의존 없이 번들에서.

## 8. 스코프 밖 (후속)

- 앱 셸 다크모드 토글, 커스텀 인룸 그리드 레이아웃, 과한 모션/애니메이션, 미인증 마케팅 랜딩, 100+ 웨비나 전용 화면, 다국어(i18n).

## 9. 결정 기록

- **B · Daylight 채택**: 하루 종일 켜두는 사내 도구에 밝고 신뢰감 있는 블루가 폭넓게 적합. (A 다크는 차후 다크모드로 흡수 가능, C는 게스트 친근함이 강점이나 사내 전사 톤엔 B.)
- **인룸 다크 유지**: 영상 집중·업계 관행. 앱 셸 라이트와 `--room-*` 토큰으로 의도적 대비.
- **Pretendard 번들**: 한국어+라틴 일관성·완성도, 자체 호스팅으로 CDN 의존 제거. (system-ui는 OS별 편차.)
- **디자인 시스템화(theme.css + 클래스)**: 산재 인라인 스타일을 한 곳으로 모아 유지보수성↑, 향후 다크모드/테마 확장 용이.
