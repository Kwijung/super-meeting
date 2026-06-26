import { TrackToggle } from "@livekit/components-react";
import { Track } from "livekit-client";
import type { PanelKind } from "./viewMode";
import { ReactionsButton } from "./ReactionsButton";

type Props = {
  activePanel: PanelKind;
  onPanel: (k: PanelKind) => void;
  participantCount: number;
  onLeave: () => void;
  whiteboardOpen: boolean;
  onToggleWhiteboard: () => void;
  identity: string;
};

function togglePanel(cur: PanelKind, want: PanelKind): PanelKind {
  return cur === want ? "none" : want;
}

export function ControlBar({ activePanel, onPanel, participantCount, onLeave, whiteboardOpen, onToggleWhiteboard, identity }: Props) {
  return (
    <div className="controls">
      <TrackToggle source={Track.Source.Microphone} className="ctrl"><span className="t">마이크</span></TrackToggle>
      <TrackToggle source={Track.Source.Camera} className="ctrl"><span className="t">비디오</span></TrackToggle>
      <TrackToggle source={Track.Source.ScreenShare} className="ctrl"><span className="t">화면 공유</span></TrackToggle>
      <button className={"ctrl" + (activePanel === "participants" ? " on" : "")} onClick={() => onPanel(togglePanel(activePanel, "participants"))}>
        <span className="ic">👥</span><span className="t">참가자 {participantCount}</span>
      </button>
      <button className={"ctrl" + (activePanel === "chat" ? " on" : "")} onClick={() => onPanel(togglePanel(activePanel, "chat"))}>
        <span className="ic">💬</span><span className="t">채팅</span>
      </button>
      <ReactionsButton identity={identity} />
      <button className={"ctrl" + (whiteboardOpen ? " on" : "")} onClick={onToggleWhiteboard}>
        <span className="ic">✏️</span><span className="t">화이트보드</span>
      </button>
      <button className="leave" onClick={onLeave}>나가기</button>
    </div>
  );
}
