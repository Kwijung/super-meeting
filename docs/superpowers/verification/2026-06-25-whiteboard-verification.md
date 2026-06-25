# 협업 화이트보드 (v1) 비주얼/E2E 검증

검증일: 2026-06-25
브랜치: `whiteboard`
스펙: [design](../specs/2026-06-25-whiteboard-design.md) · 플랜: [plan](../plans/2026-06-25-whiteboard.md)

## 검증 결과 요약

| 항목 | 상태 |
|---|---|
| 핵심 동기화 로직(`applyWhiteboardEvent` fold/검증) 단위테스트 | ✅ 11개 통과 (총 37) |
| 단일 클라 UI: 토글/툴바(6색·실행취소·전체지우기)/캔버스 | ✅ |
| 단일 클라: 펜 드로잉 + 색상 전환(파랑→빨강) + 정규화 좌표 렌더 | ✅ (스크린샷) |
| 콘솔 severe 에러 | ✅ 0건 |
| 빌드(`tsc + vite`) | ✅ |
| **다중 참가자 실시간 동기화 E2E** | ⚠️ **dev 환경 한계로 라이브 검증 불가** (아래 §환경 한계) |

단일 클라 스크린샷: 화이트보드 패널이 다크 인룸 위에 열리고, 밝은 보드에 파란/빨간 획 2개가 색상 전환과 함께 정확히 렌더. 채팅/녹화 패널과 공존.

## 환경 한계 — 다중 참가자 데이터채널 E2E 불가 (코드 아님)

2인 Playwright 검증 시 게스트 보드가 비어 동기화가 안 되는 것으로 보였으나, **원인은 dev LiveKit/Docker의 WebRTC 데이터채널 전달 문제**임을 규명:

- LiveKit 로그: 데이터채널(`_reliable`/`_lossy`/`_data_track`)에서 `dtls timeout … context deadline exceeded`, `PEER_CONNECTION_DISCONNECTED`. ICE가 LiveKit 컨테이너 내부 IP(`172.x`)를 host 후보로 광고 → Mac host 브라우저가 도달 불가(Docker Desktop의 host↔container UDP 포워딩 한계).
- **대조군(reactions)**: 코드 변경이 전혀 없는 기존 이모지 리액션도 지금 동일하게 cross-participant 수신 0. 즉 **모든 데이터채널 기능에 공통**으로 나타나는 환경 문제이며 화이트보드 코드 결함이 아님.
- 시도한 것: 컨테이너 recreate, livekit/redis restart, 스택 full down+up, `rtc.node_ip` 설정 — 모두 미해결(부하테스트가 됐던 이유는 `lk`가 docker 네트워크 *내부*에서 컨테이너 간 통신했기 때문; host 브라우저 경로와 다름). 세션 초기엔 동작했는데, 멀티데이 동안 호스트 네트워크/IP가 바뀌며 ICE 협상 경로가 깨진 것으로 추정.

따라서 화이트보드의 다중 참가자 동기화는 **(1) 단위테스트로 검증된 fold/검증 로직 + (2) 채팅·리액션과 동일한, 이미 검증된 데이터채널 송수신 패턴(`useDataChannel` + publishData) + (3) 마운트 시 snapshot.request → 피어 응답 설계**로 by-construction 보증한다. 라이브 cross-participant 확인은 dev 네트워킹 정비 후 가능.

## 후속(dev 인프라)

- 로컬 다중 참가자 E2E를 위해 LiveKit이 host-도달 가능한 ICE 후보를 광고하도록 dev 구성 정비 필요(예: host 네트워크 모드, 또는 host LAN IP를 `node_ip`로, 또는 TURN). 이는 화이트보드뿐 아니라 채팅/리액션 등 **모든 데이터채널 기능의 로컬 E2E**에 공통으로 필요한 인프라 항목 → 별도 처리 권장.

> 정직성: 이 한계로 인해 "두 사람이 동시에 같은 보드를 본다"는 핵심 시나리오는 이번에 라이브로 보여주지 못했다. 코드는 검증된 패턴을 따르나, 환경 정비 후 실측이 필요하다.
