# 인룸 이모지 리액션 비주얼/E2E 검증

검증일: 2026-06-25
브랜치: `emoji-reactions`
스펙: [design](../specs/2026-06-25-emoji-reactions-design.md) · 플랜: [plan](../plans/2026-06-25-emoji-reactions.md)

## 방법

dev 스택(docker compose + cp-server :8080 + Vite :5175)에서 Playwright(Chrome 채널 + fake media)로 **2 참가자**(호스트 alice + 게스트 방문자박)를 같은 회의에 입장시키고 리액션을 주고받아 검증. 도구: 스크래치패드 `capture-reactions.mjs`.

## 결과

| 항목 | 결과 |
|---|---|
| 양쪽 참가자 리액션 바 렌더(이모지 6개) | ✅ |
| 호스트가 ❤️ 클릭 → 본인 self-echo floating | ✅ (host 1) |
| 같은 클릭이 게스트 화면에 수신·렌더(이모지 + "alice" 이름) | ✅ (guest 1) |
| 게스트가 반응 → 호스트가 수신 | ✅ (host floating 누적) |
| 리액션 바가 영상 위, LiveKit 컨트롤바와 안 겹침 | ✅ |
| 콘솔 severe 에러 | ✅ 0건 |
| 기존 단위 테스트 | ✅ 26 통과 |

스크린샷(게스트 시점): 두 참가자 타일 + 하단 중앙 리액션 바 + 떠오르는 ❤️ 아래 "alice" 라벨. 다크 인룸 브랜드 톤에 부합.

## 결론

리액션 데이터 흐름이 양방향으로 동작 확인: 클릭 → 로컬 self-echo + 데이터채널 broadcast → 상대 참가자 렌더. parseReaction 화이트리스트/타입 가드로 채팅·녹화 트래픽과 공존 안전. 백엔드 변경·영속화 없음. 폴리시 불필요(배치·가독성·콘솔 모두 양호).

> 정직한 한계: 떠오르는 애니메이션의 부드러움 자체는 육안 판단(자동 단언 아님). reduced-motion은 전역 `animation:none` 규칙으로 정지 표시(모션 없음) — 의도된 접근성 동작.
