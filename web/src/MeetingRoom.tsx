import { LiveKitRoom, VideoConference } from "@livekit/components-react";
import "@livekit/components-styles";
import { type RoomOptions, VideoPresets } from "livekit-client";
import { LIVEKIT_URL } from "./api";
import { ChatPanel } from "./ChatPanel";
import { RecordingControls } from "./RecordingControls";
import { ReactionsOverlay } from "./ReactionsOverlay";
import { Whiteboard } from "./WhiteboardRoom";

// 50인 인터랙티브 강화: 모듈 레벨 상수로 두어 렌더마다 재생성/재연결되지 않게 한다.
// - adaptiveStream: 화면에 보이는(=VideoConference 현재 페이지) 타일만 표시 크기에 맞는
//   계층을 구독하고, 안 보이는 타일은 구독을 일시정지 → 다운링크가 페이지당 타일 수로 수렴.
// - dynacast: 아무도 구독하지 않는 simulcast 계층은 publisher가 송출 중단 → 업링크 절약.
// - simulcast 3계층(저/중/원본): SFU가 구독자 사정에 맞는 계층을 전달.
const roomOptions: RoomOptions = {
  adaptiveStream: { pixelDensity: "screen" },
  dynacast: true,
  publishDefaults: {
    simulcast: true,
    videoSimulcastLayers: [VideoPresets.h180, VideoPresets.h360],
  },
};

type Props = {
  token: string;
  room: string;
  identity: string;
  onLeave: () => void;
};

export function MeetingRoom({ token, room, identity, onLeave }: Props) {
  return (
    <LiveKitRoom
      token={token}
      serverUrl={LIVEKIT_URL}
      options={roomOptions}
      connect={true}
      onDisconnected={onLeave}
      data-lk-theme="default"
      style={{
        height: "100vh",
        display: "flex",
        // LiveKit 컨트롤 액센트를 브랜드 블루로
        ["--lk-accent-bg" as string]: "var(--accent)",
        ["--lk-accent-fg" as string]: "#ffffff",
      }}
    >
      <div style={{ flex: 1, minWidth: 0, overflow: "hidden", position: "relative" }}>
        <VideoConference />
        <ReactionsOverlay identity={identity} />
        <Whiteboard />
      </div>
      <ChatPanel room={room} identity={identity} />
      <RecordingControls room={room} identity={identity} />
    </LiveKitRoom>
  );
}
