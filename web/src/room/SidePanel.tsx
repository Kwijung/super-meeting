import type { PanelKind } from "./viewMode";
import { ChatPanel } from "../ChatPanel";

type Props = { kind: PanelKind; onClose: () => void; room: string; identity: string };

const TITLES: Record<string, string> = { chat: "채팅", participants: "참가자", recordings: "녹화" };

export function SidePanel({ kind, onClose, room, identity }: Props) {
  if (kind === "none") return null;
  return (
    <aside className="side-panel">
      <div className="sp-head">
        <span>{TITLES[kind]}</span>
        <button className="sp-x" onClick={onClose} aria-label="닫기">✕</button>
      </div>
      <div className="sp-body">
        {kind === "chat" && <ChatPanel room={room} identity={identity} />}
        {/* participants / recordings 패널은 Task 3b/3c에서 추가 */}
      </div>
    </aside>
  );
}
