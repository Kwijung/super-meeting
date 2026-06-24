import { LiveKitRoom, VideoConference } from "@livekit/components-react";
import "@livekit/components-styles";
import { LIVEKIT_URL } from "./api";
import { ChatPanel } from "./ChatPanel";
import { RecordingControls } from "./RecordingControls";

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
      connect={true}
      onDisconnected={onLeave}
      data-lk-theme="default"
      style={{ height: "100vh", display: "flex" }}
    >
      <div style={{ flex: 1, minWidth: 0, overflow: "hidden" }}>
        <VideoConference />
      </div>
      <ChatPanel room={room} identity={identity} />
      <RecordingControls room={room} identity={identity} />
    </LiveKitRoom>
  );
}
