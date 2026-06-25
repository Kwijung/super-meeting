# 설계: 인룸 이모지 리액션

작성일: 2026-06-25
선행: 코어 회의/채팅/녹화 + 랜딩/게스트 + adaptiveStream + Daylight UI 완료(master). 화이트보드는 이 다음 별도 사이클.

## 1. 개요

회의 중 참가자가 이모지 버튼(👍 ❤️ 😂 🎉 😮 👏)을 누르면, 모두의 화면(영상 스테이지) 위로 이모지가 떠올라 페이드아웃되고 보낸 사람 이름이 작게 표시된다(Zoom/Meet 스타일). **클라이언트 전용**으로, 이미 쓰는 **LiveKit 데이터 채널** 위에 얹는다 — 백엔드 변경·영속화 없음. (채팅 메시지의 이모지 리액션과는 별개 기능.)

## 2. 아키텍처 / 데이터 흐름

```
[보낸 클라]  이모지 클릭
  ├─ 로컬에 즉시 추가(LiveKit은 자기 publishData를 echo 안 함 → 본인도 봐야 하므로)
  └─ room.localParticipant.publishData( JSON {type:"reaction", data:{emoji, sender}}, reliable )
        │  (LiveKit SFU가 전 참가자에게 전달)
        ▼
[받는 클라]  useDataChannel 구독 → type==="reaction" 필터 → 플로팅 애니메이션 렌더
```

- 전송은 **클라이언트가 데이터 채널로 직접 broadcast**(채팅처럼 REST→백엔드 경유하지 않음). 리액션은 ephemeral·고빈도라 백엔드 왕복/검증/영속이 불필요.
- `{type, data}` JSON(camelCase) 규약은 채팅/녹화 이벤트와 동일.
- 애니메이션 키용 고유 id는 수신/클릭 시 클라이언트가 생성(payload에 불필요).

### 데이터 채널 공존 안전성 (확인됨)
같은 데이터 채널을 채팅·녹화·리액션이 공유한다. 검증 결과 충돌 없음:
- `chat.ts` `applyEvent`: 이벤트에 `data` 객체가 없거나 모르는 `type`이면 **state 그대로 반환** → 리액션 이벤트 무시.
- `RecordingControls`: `type.startsWith("recording.")` 만 처리 → 리액션 무시.
- 신규 리액션 컴포넌트: `type==="reaction"` 만 처리.

## 3. UI / 동작

- **트리거 바**: 영상 스테이지 위에 떠 있는(absolute) 슬림 바. 이모지 6개 버튼. LiveKit 컨트롤바(스테이지 하단)와 겹치지 않게 그 **위쪽**(예: `bottom` 오프셋으로 컨트롤바 위)에 중앙 배치.
- **플로팅 표시**: 클릭/수신 시 해당 이모지가 스테이지 하단에서 위로 떠오르며(translateY ~ -180px) 페이드아웃(~3s), 이모지 아래 작은 보낸사람 이름. 가로 위치는 약간 랜덤 분산(겹침 완화). 애니메이션 종료 후 상태에서 제거.
- 본인 리액션도 즉시 보이고, 다른 참가자에게 실시간 전파.
- `prefers-reduced-motion`이면 떠오르는 애니메이션 대신 잠깐 표시 후 사라지게(접근성).

## 4. 컴포넌트 / 파일

- **신규 `web/src/reactions.ts`** — 순수 모듈(단위테스트 대상):
  - `export const REACTION_EMOJIS: string[]` = `["👍","❤️","😂","🎉","😮","👏"]`
  - `export type ReactionEvent = { type: "reaction"; data: { emoji: string; sender: string } }`
  - `export function buildReaction(emoji: string, sender: string): ReactionEvent`
  - `export function parseReaction(raw: unknown): { emoji: string; sender: string } | null` — `type==="reaction"`이고 `data.emoji`가 화이트리스트(REACTION_EMOJIS)이며 `data.sender`가 문자열일 때만 반환, 아니면 null(잘못된/타 이벤트 무시).
- **신규 `web/src/ReactionsOverlay.tsx`** — `<LiveKitRoom>` 안에 위치(룸 컨텍스트 필요). props `{ identity: string }`.
  - `useDataChannel`로 수신 → `parseReaction` → 통과 시 floating 항목 추가(고유 id + 랜덤 x).
  - 트리거 바: 이모지 버튼 클릭 → `useLocalParticipant()`/room의 `localParticipant.publishData(encode(buildReaction(emoji, identity)), { reliable: true })` + 로컬 floating 항목 추가.
  - floating 항목은 setTimeout(~3s)으로 제거(unmount 가드).
- **수정 `web/src/MeetingRoom.tsx`** — 영상 스테이지 `<div>`를 `position: relative`로 하고 그 안에 `<ReactionsOverlay identity={identity} />` 렌더. `VideoConference`/`ChatPanel`/`RecordingControls`/`roomOptions`/로직 불변.
- **스타일**: 플로팅 keyframes(float-up + fade)는 `theme.css` 또는 컴포넌트 `<style>`. 색/모서리는 브랜드 토큰.

## 5. 테스트

- **단위(vitest)** `reactions.test.ts`: `buildReaction` 모양, `parseReaction`이 (a) 유효 리액션 파싱, (b) 화이트리스트 밖 이모지 거부, (c) 타 type(`message.created`/`recording.*`) null, (d) 잘못된 payload(비객체/누락) null.
- **빌드**: `npm run build`.
- **Playwright 스모크**: 2 참가자, 한쪽이 리액션 → 트리거 바 렌더 + 데이터 흐름 + 콘솔 severe 에러 0 확인(애니메이션 자체는 육안/베스트에포트).

## 6. 스코프 밖 (후속)

- 손들기(raise hand), 커스텀/스킨톤 이모지, 리액션 영속·집계·통계, 특정 참가자 타일에 고정되는 리액션, 리액션 사운드.

## 7. 결정 기록

- **클라이언트 직접 데이터채널 broadcast**: ephemeral·고빈도 → 백엔드 왕복/영속 불필요(채팅과 다른 경로). 단순·저지연.
- **`{type,data}` camelCase 규약 계승**: 기존 이벤트와 일관, 채팅 `applyEvent`가 모르는 type/dataless를 무시하므로 공존 안전.
- **영상 위 플로팅 + 이름**: 활기·존재감(시안 단계 사용자 선택). reduced-motion 대응.
- **순수 `reactions.ts` 분리**: 데이터채널 I/O와 무관한 직렬화/검증 로직을 테스트 가능 단위로 격리.
