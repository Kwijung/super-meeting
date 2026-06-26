import { useState } from "react";
import { LiveKitRoom, RoomAudioRenderer } from "@livekit/components-react";
import "@livekit/components-styles";
import { type RoomOptions, VideoPresets } from "livekit-client";
import { LIVEKIT_URL } from "./api";
import { ChatPanel } from "./ChatPanel";
import { RecordingControls } from "./RecordingControls";
import { ReactionsOverlay } from "./ReactionsOverlay";
import { Whiteboard } from "./WhiteboardRoom";
import { Stage } from "./room/Stage";
import { TopBar } from "./room/TopBar";
import type { ViewMode } from "./room/viewMode";

const roomOptions: RoomOptions = {
  adaptiveStream: { pixelDensity: "screen" },
  dynacast: true,
  publishDefaults: { simulcast: true, videoSimulcastLayers: [VideoPresets.h180, VideoPresets.h360] },
};

type Props = { token: string; room: string; identity: string; title?: string; onLeave: () => void };

export function MeetingRoom({ token, room, identity, title, onLeave }: Props) {
  const [view, setView] = useState<ViewMode>("gallery");
  const [startMs] = useState(() => Date.now());
  const [copied, setCopied] = useState(false);

  async function copyInvite() {
    try { await navigator.clipboard?.writeText(`${location.origin}/room/${room}`); setCopied(true); setTimeout(() => setCopied(false), 1500); } catch { /* best-effort */ }
  }

  return (
    <LiveKitRoom
      token={token}
      serverUrl={LIVEKIT_URL}
      options={roomOptions}
      connect={true}
      onDisconnected={onLeave}
      data-lk-theme="default"
      className="room-shell"
      style={{ ["--lk-accent-bg" as string]: "var(--accent)", ["--lk-accent-fg" as string]: "#ffffff" }}
    >
      <RoomAudioRenderer />
      <TopBar title={title} startMs={startMs} recording={false} view={view} onView={setView}
              onShowRecordings={() => {}} onCopyInvite={copyInvite} copied={copied} />
      <div className="room-body">
        <div className="room-main">
          <Stage view={view} />
          <ReactionsOverlay identity={identity} />
          <Whiteboard />
        </div>
        <ChatPanel room={room} identity={identity} />
        <RecordingControls room={room} identity={identity} />
      </div>
    </LiveKitRoom>
  );
}
