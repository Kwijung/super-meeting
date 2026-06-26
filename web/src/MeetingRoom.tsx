import { useState } from "react";
import { LiveKitRoom, RoomAudioRenderer, useParticipants } from "@livekit/components-react";
import "@livekit/components-styles";
import { type RoomOptions, VideoPresets } from "livekit-client";
import { LIVEKIT_URL } from "./api";
import { ReactionsOverlay } from "./ReactionsOverlay";
import { Whiteboard } from "./WhiteboardRoom";
import { Stage } from "./room/Stage";
import { TopBar } from "./room/TopBar";
import { ControlBar } from "./room/ControlBar";
import { SidePanel } from "./room/SidePanel";
import { useRecording } from "./room/useRecording";
import type { ViewMode, PanelKind } from "./room/viewMode";
import type { JoinOptions } from "./PreJoin";

const roomOptions: RoomOptions = {
  adaptiveStream: { pixelDensity: "screen" },
  dynacast: true,
  publishDefaults: { simulcast: true, videoSimulcastLayers: [VideoPresets.h180, VideoPresets.h360] },
};

type Props = { token: string; room: string; identity: string; title?: string; join: JoinOptions; onLeave: () => void };

export function MeetingRoom({ token, room, identity, title, join, onLeave }: Props) {
  const opts: RoomOptions = {
    ...roomOptions,
    videoCaptureDefaults: { deviceId: join.videoDeviceId },
    audioCaptureDefaults: { deviceId: join.audioDeviceId },
  };
  return (
    <LiveKitRoom
      token={token}
      serverUrl={LIVEKIT_URL}
      options={opts}
      connect={true}
      video={join.videoEnabled}
      audio={join.audioEnabled}
      onDisconnected={onLeave}
      data-lk-theme="default"
      className="room-shell"
      style={{ ["--lk-accent-bg" as string]: "var(--accent)", ["--lk-accent-fg" as string]: "#ffffff" }}
    >
      <RoomAudioRenderer />
      <RoomInner room={room} identity={identity} title={title} onLeave={onLeave} />
    </LiveKitRoom>
  );
}

function RoomInner({ room, identity, title, onLeave }: { room: string; identity: string; title?: string; onLeave: () => void }) {
  const [view, setView] = useState<ViewMode>("gallery");
  const [panel, setPanel] = useState<PanelKind>("none");
  const [wbOpen, setWbOpen] = useState(false);
  const [startMs] = useState(() => Date.now());
  const [copied, setCopied] = useState(false);
  const participants = useParticipants();
  const rec = useRecording(room, identity);

  async function copyInvite() {
    try { await navigator.clipboard?.writeText(`${location.origin}/room/${room}`); setCopied(true); setTimeout(() => setCopied(false), 1500); } catch { /* best-effort */ }
  }

  return (
    <>
      <TopBar title={title} startMs={startMs} recording={rec.recording} view={view} onView={setView}
              onShowRecordings={() => setPanel("recordings")} onCopyInvite={copyInvite} copied={copied} />
      <div className="room-body">
        <div className="room-main">
          <Stage view={view} />
          <ReactionsOverlay identity={identity} />
          <Whiteboard open={wbOpen} />
        </div>
        <SidePanel kind={panel} onClose={() => setPanel("none")} room={room} identity={identity} refreshSignal={rec.refreshSignal} />
      </div>
      <ControlBar activePanel={panel} onPanel={setPanel} participantCount={participants.length} onLeave={onLeave}
                  whiteboardOpen={wbOpen} onToggleWhiteboard={() => setWbOpen((o) => !o)} identity={identity}
                  recording={rec.recording} recInFlight={rec.actionInFlight} onToggleRecord={() => rec.recording ? rec.stop() : rec.start()} />
    </>
  );
}
