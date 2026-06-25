# 설계: 협업 화이트보드 (v1, 커스텀·확장형)

작성일: 2026-06-25
선행: 코어 회의/채팅/녹화 + 랜딩/게스트 + Daylight UI + 이모지 리액션 완료(master). 화이트보드는 이모지 다음 두 번째 인룸 협업 기능.

## 1. 개요

회의 참가자가 함께 그리는 공유 캔버스. v1은 **커스텀 캔버스**(라이브러리 미사용)로 펜(자유 그리기)·색상·전체 지우기·실행취소를 제공하고, 도형/텍스트 등 풀기능은 **확장형 element 모델 위에서 추후 고도화**한다. 실시간 동기화는 이미 쓰는 **LiveKit 데이터 채널**, 늦참 동기화는 **피어 스냅샷**으로 처리한다 — 백엔드 변경·영속화 없음(영속화는 고도화 항목).

## 2. 아키텍처 / 데이터 흐름

```
[그린 클라]  pointerup(완성된 한 획)
  ├─ 로컬 보드 상태에 추가(self) + 캔버스 렌더
  └─ publishData {type:"whiteboard.stroke", data:{element}}  (topic 없음, reliable)
        ▼
[다른 클라]  useDataChannel 수신 → whiteboard.* 필터 → applyWhiteboardEvent → 렌더

[늦참 클라]  마운트 시 publishData {type:"whiteboard.snapshot.request", data:{}}
        ▼
[기존 피어]  수신 → publishData {type:"whiteboard.snapshot", data:{elements}}
        ▼
[늦참 클라]  첫 snapshot만 적용(이후 무시), 이미 받은 live stroke와 병합
```

- 각 클라이언트는 룸에 있는 동안 모든 whiteboard 이벤트를 **인메모리 보드 상태**로 fold(채팅 `applyEvent` 패턴). 캔버스 토글 표시 여부와 무관하게 누적.
- 전송은 클라이언트가 데이터 채널로 직접 broadcast(영속화 없음, 채팅과 다른 경로). `{type,data}` camelCase 규약 계승.

### 2.1 element 모델 (확장형)
- 보드 상태 = `Element[]`.
- v1 element: `{ id: string; type: "stroke"; color: string; width: number; points: Point[] }`, `Point = { x: number; y: number }`.
- **좌표는 정규화(0~1)**: 그릴 때 `포인터좌표 / 캔버스크기`로 저장, 렌더 시 `좌표 * 로컬캔버스크기`. 서로 다른 화면 크기에서 동일 위치 렌더.
- 확장: 향후 `{type:"rect"...}`/`{type:"text"...}` 추가 시 union에 더하고 apply/render에 분기 추가(데이터 모델 불변).

### 2.2 이벤트 (같은 데이터 채널, topic 없음)
- `whiteboard.stroke` · `data: { element: Element }` — 완성된 한 획.
- `whiteboard.clear` · `data: {}` — 전체 지우기.
- `whiteboard.snapshot.request` · `data: {}` — 늦참 요청.
- `whiteboard.snapshot` · `data: { elements: Element[] }` — 현재 보드 전체.
- 색상 화이트리스트(stroke.color 검증용): `["#0F1A2B","#2563EB","#DC2626","#16A34A","#F59E0B","#FFFFFF"]`(잉크/블루/레드/그린/앰버/화이트). 화이트리스트 밖 색·잘못된 element는 거부.

### 2.3 공존 안전
같은 데이터 채널을 채팅·녹화·리액션·화이트보드가 공유. 충돌 없음:
- chat `applyEvent`: 모르는 type(`whiteboard.*`)은 default로 state 그대로 반환.
- `RecordingControls`: `recording.` 프리픽스만 처리.
- `ReactionsOverlay`: `parseReaction`(type==="reaction")만.
- 화이트보드: `whiteboard.`로 시작하는 이벤트만 처리, parse 검증 통과한 것만 적용.

## 3. UI / 동작

- **토글**: 영상 스테이지 위 "화이트보드" 토글 버튼(리액션 바 인근/컨트롤 영역). 켜면 캔버스가 스테이지를 덮고, 끄면 영상 복귀. 토글은 개인 뷰, 보드 상태는 공유.
- **툴바**(캔버스 상단/측면): 펜 색상 스와치(§2.2 6색) + 전체 지우기 + 실행취소(내가 그린 마지막 획 제거 후 `whiteboard.clear`+재전송이 아니라, 로컬 제거 + 해당 element 제거 이벤트). 단순화를 위해 v1 실행취소는 "내 마지막 획 제거"를 `whiteboard.erase`(data:{id}) 이벤트로 broadcast.
- **그리기**: `<canvas>` + 포인터 이벤트. pointerdown→move로 점 수집(정규화), pointerup에 element 확정 → 로컬 추가 + `whiteboard.stroke` broadcast.
- 다크 인룸 톤(브랜드 토큰). 캔버스 배경은 밝은 보드(예: #FFFFFF 또는 매우 밝은 회색)로 가독성 확보.

> 이벤트 보강: `whiteboard.erase` · `data:{ id }` — 특정 element 제거(실행취소/향후 획별 지우개 공용). apply가 해당 id 제거.

## 4. 파일 / 컴포넌트

- **신규 `web/src/whiteboard.ts`** (순수, 단위테스트 대상):
  - 타입 `Point`, `Element`, `WhiteboardState = Element[]`, 이벤트 유니온.
  - `WB_COLORS: readonly string[]`.
  - `applyWhiteboardEvent(state: Element[], event: unknown): Element[]` — `whiteboard.stroke`→append(중복 id 무시), `whiteboard.clear`→[], `whiteboard.snapshot`→교체, `whiteboard.erase`→id 제거, 그 외/잘못된 것→state 그대로.
  - `parseWhiteboardEvent(raw: unknown)` 또는 element 검증 헬퍼(색 화이트리스트·points 형식 검증).
  - 빌더: `strokeEvent(element)`, `clearEvent()`, `eraseEvent(id)`, `snapshotEvent(elements)`, `snapshotRequestEvent()`.
- **신규 `web/src/WhiteboardCanvas.tsx`** — props `{ elements, color, onStroke(element), enabled }`. 캔버스에 elements 렌더(정규화→픽셀), 포인터 드로잉으로 새 stroke 생성 시 `onStroke` 호출. 로컬 id 생성.
- **신규 `web/src/Whiteboard.tsx`** — 룸 통합. props `{ identity }`. 보드 상태(useState) + `useDataChannel` 송수신(applyWhiteboardEvent) + 마운트 시 snapshot.request + snapshot 응답/적용(첫 응답만) + 토글 버튼 + 색/지우기/실행취소 툴바 + `<WhiteboardCanvas>`.
- **수정 `web/src/MeetingRoom.tsx`** — 영상 스테이지 div에 `<Whiteboard identity={identity}/>` 마운트(리액션 오버레이와 공존). `roomOptions`/LiveKitRoom/패널 불변.
- **수정 `web/src/theme.css`** — 화이트보드 패널/툴바/토글/캔버스 스타일(브랜드 토큰).

## 5. 테스트

- **단위(vitest)** `whiteboard.test.ts`: `applyWhiteboardEvent` — stroke append(+중복 id 무시), clear→[], snapshot 교체, erase id 제거, 모르는 type/잘못된 payload는 state 그대로; 색 화이트리스트/points 검증.
- **빌드**: `npm run build`.
- **Playwright 2참가자**: 한쪽이 한 획 그림 → 상대 화면에 표시; 늦참(세 번째 또는 새 컨텍스트)이 snapshot으로 기존 보드 수신; clear 동기화; 콘솔 severe 에러 0. 그리기 정밀도는 육안/베스트에포트.

## 6. 스코프 밖 (고도화)

- 도형(rect/원/선)·텍스트 element, 획별 지우개(드래그), 실시간 점 스트리밍(획 진행 중 부드럽게), 단일 응답자 스냅샷 선출(현 v1은 첫 응답 채택·중복 허용), 백엔드 영속화/보드 저장·다시보기, 멀티페이지, undo/redo 스택(다중), 줌/팬.

## 7. 결정 기록

- **커스텀 + 확장형 모델**: "풀기능 지향하되 커스텀·점진 고도화" 선택 → 라이브러리(tldraw 등) 미채택, element union으로 확장 여지 확보.
- **실시간 + 피어 스냅샷(백엔드 없음)**: 늦참 누적 상태를 백엔드 없이 해결(가벼움·iterate). 영속화는 고도화.
- **정규화 좌표**: 참가자별 캔버스 크기 차이를 흡수.
- **완성 획 broadcast(점 스트리밍 아님)**: v1 단순·저트래픽. 부드러운 실시간 스트리밍은 고도화.
- **데이터채널 공존**: `whiteboard.*` 네임스페이스 + 각 소비자 양성 필터로 채팅/녹화/리액션과 안전 공존(이모지에서 검증된 패턴).
