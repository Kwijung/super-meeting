# UI 리디자인 (Daylight) 비주얼 검증

검증일: 2026-06-25
브랜치: `ui-redesign-daylight`
스펙: [design](../specs/2026-06-24-ui-redesign-daylight-design.md) · 플랜: [plan](../plans/2026-06-24-ui-redesign-daylight.md)

## 방법

실행 중인 dev 스택(cp-server :8080, Vite :5173, docker compose)에서 Playwright(Chrome 채널 + fake media)로 전 화면을 캡처해 육안 검수. 도구: 스크래치패드 `capture-ui.mjs`.

## 캡처한 화면 (6)

`/login`, 로그인 후 `/`(랜딩), 게스트 이름입장(`/room/{id}` 미로그인), 인룸(호스트), 인룸(게스트, 2타일), `/room/no-such`(없음).

## 체크리스트 결과

| 항목 | 결과 |
|---|---|
| 로고 표시(마크+워드마크) | ✅ 전 화면 |
| Daylight 라이트 배경(#F6F8FB) + 브랜드 블루 액센트 | ✅ 앱 셸 |
| 템플릿 협소 중앙정렬 레이아웃 제거 | ✅ (full-bleed 셸/상단바) |
| 인룸 다크 + 브랜드 블루(녹화 시작·전송 버튼 블루) | ✅ |
| 인룸 게스트 2타일 그리드(본인+호스트) | ✅ |
| Pretendard 한글 렌더 | ✅ |
| 회의코드 모노(.code) | ✅ 랜딩 "내 기록" |
| 콘솔 severe 에러 | ✅ 0건 |

## 발견 → 폴리시 (commit f4b15c2)

육안 검수에서 발견해 수정:
1. **(실제 결함)** 랜딩 "만들기"/"참가" 버튼 라벨이 2줄로 줄바꿈 → `.btn`에 `white-space: nowrap` 추가. 재캡처로 한 줄 렌더 확인.
2. **(a11y)** 버튼 키보드 포커스 링 없음 → `.btn:focus-visible` 추가.
3. **(UX)** guest-left 화면에 "홈으로 돌아가기" 링크 없음(재입장 버튼만) → 홈 링크 복원.

## 결론

전 화면 Daylight 브랜드 일관 적용, 콘솔 에러 0, 기존 vitest 20개 통과, 빌드 성공. 인룸은 의도대로 다크+브랜드 블루로 통일. 폴리시 후 재검수 통과.

> 정직한 한계: 시각 완성도는 스크린샷 육안 판단(자동 단언 아님). LiveKit `<VideoConference>` 컨트롤바 라벨(Microphone/Camera 등)은 LiveKit 기본 영문 — 현재 범위 밖(후속 i18n 가능).
