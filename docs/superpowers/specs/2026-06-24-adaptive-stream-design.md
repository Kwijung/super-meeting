# 설계: adaptiveStream + simulcast/dynacast (50인 인터랙티브 강화)

작성일: 2026-06-24
선행: 규모/부하 분석([scale-and-load-test](../verification/2026-06-24-scale-and-load-test.md)) — "~50인 인터랙티브는 adaptiveStream + simulcast + 격자 페이지네이션 필요"가 결론.

## 1. 개요

현재 `MeetingRoom`은 `<LiveKitRoom>` + 내장 `<VideoConference>`만 쓰고, 대역폭/렌더 최적화 옵션이 모두 꺼져 있다. 50인 회의에서 O(N²) 비디오 다운링크가 클라이언트를 짓누른다. 이 작업은 **`<LiveKitRoom>`에 `RoomOptions`를 주입해 세 레버를 켠다.** 격자 페이지네이션은 `<VideoConference>`가 이미 내장하므로 새로 만들지 않는다.

## 2. 변경 (단일 파일: `web/src/MeetingRoom.tsx`)

```tsx
import { RoomOptions, VideoPresets } from "livekit-client";

const roomOptions: RoomOptions = {
  adaptiveStream: { pixelDensity: "screen" }, // 안 보이는/작은 타일 구독 일시정지·해상도 자동(HiDPI 고려)
  dynacast: true,                              // 미구독 simulcast 계층 송출 중단
  publishDefaults: {
    simulcast: true,
    videoSimulcastLayers: [VideoPresets.h180, VideoPresets.h360], // 저·중 계층(+원본 = 3계층)
  },
};
// <LiveKitRoom options={roomOptions} token=... serverUrl=... connect onDisconnected ...>
```

- `roomOptions`는 렌더마다 새 객체가 되지 않도록 **컴포넌트 밖 상수** 또는 `useMemo`로 안정화한다(LiveKitRoom이 options 변경 시 재연결할 수 있으므로).
- `<VideoConference>`·`ChatPanel`·`RecordingControls`·props·게스트/호스트 경로는 변경 없음(한 번 적용으로 양쪽 적용).

## 3. 동작 근거

- **adaptiveStream**: `<VideoConference>`가 현재 페이지에 렌더한 타일만 "보이는" 것으로 간주 → 보이는 타일은 표시 크기에 맞는 simulcast 계층 구독, 안 보이는 타일은 구독 일시정지. ⇒ 실질 다운링크가 **전체 N이 아니라 페이지당 타일 수**로 수렴.
- **dynacast**: 어떤 구독자도 특정 계층을 안 보면 publisher가 그 계층 송출을 멈춤 → 업링크 절약.
- **simulcast(3계층)**: publisher가 저/중/원본을 동시 송출 → SFU가 구독자 사정에 맞는 계층 전달(adaptiveStream과 짝).

## 4. 테스트 / 검증

- **타입/빌드**: `npm run build`(tsc) — `RoomOptions`/`VideoPresets` 타입 정합.
- **기존 단위 테스트**: `npm test` 20개 유지(이 변경은 api/chat/recording 로직과 무관).
- **기능 스모크(Playwright)**: 데모 하니스로 호스트·게스트 룸 접속 + 컨트롤/타일 렌더 정상 확인(회귀 없음).
- **정직한 한계**: adaptiveStream의 대역폭 절감은 "안 보이는 타일 구독 정지" **메커니즘으로 보장**되는 것 → 새 A/B 측정이 아니라 메커니즘 + §선행 부하분석으로 근거. 실브라우저 다수 A/B는 범위 밖.

## 5. 스코프 밖 (후속)

- 커스텀 페이지네이션 그리드/페이지당 타일 수 수동 조절(VideoConference 기본값으로 충분).
- 100+ 웨비나/HLS Egress 모드(별도 작업).
- 활성화자 전용 오디오 구독 강제, 코덱(VP9/AV1) 전환.

## 6. 결정 기록

- **내장 VideoConference 유지**: 격자 페이지네이션이 이미 내장 → 최소 변경, 프레임워크 활용. (커스텀 그리드는 현 단계 이득 적어 후속.)
- **adaptiveStream=`{pixelDensity:"screen"}`**: 단순 `true`보다 HiDPI(레티나)에서 표시 크기에 맞는 해상도 요청 → 불필요한 고해상도 구독 방지.
- **simulcast 계층 h180/h360(+원본)**: 표준 프리셋. 세부는 구현 중 조정 가능.
