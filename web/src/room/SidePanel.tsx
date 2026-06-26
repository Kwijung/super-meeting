import type { PanelKind } from "./viewMode";
import { ChatPanel } from "../ChatPanel";
import { useParticipants } from "@livekit/components-react";
import { RecordingsPanel } from "./RecordingsPanel";

type Props = { kind: PanelKind; onClose: () => void; room: string; identity: string; refreshSignal: number };

const TITLES: Record<string, string> = { chat: "채팅", participants: "참가자", recordings: "녹화" };

function ParticipantsList() {
  const ps = useParticipants();
  return (<div className="plist">{ps.map((p) => (
    <div key={p.sid} className="plist-row"><span>{p.identity}{p.isLocal ? " (나)" : ""}</span>
      <span className="muted">{p.isMicrophoneEnabled ? "🎤" : "🔇"} {p.isCameraEnabled ? "📹" : "—"}</span></div>))}</div>);
}

export function SidePanel({ kind, onClose, room, identity, refreshSignal }: Props) {
  if (kind === "none") return null;
  return (
    <aside className="side-panel">
      <div className="sp-head">
        <span>{TITLES[kind]}</span>
        <button className="sp-x" onClick={onClose} aria-label="닫기">✕</button>
      </div>
      <div className="sp-body">
        {kind === "chat" && <ChatPanel room={room} identity={identity} />}
        {kind === "participants" && <ParticipantsList />}
        {kind === "recordings" && <RecordingsPanel room={room} refreshSignal={refreshSignal} />}
      </div>
    </aside>
  );
}
