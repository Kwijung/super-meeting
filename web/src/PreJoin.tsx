import { useState } from "react";
import { PreJoin as LkPreJoin, type LocalUserChoices } from "@livekit/components-react";
import { Logo } from "./components/Logo";

export type JoinOptions = { name: string; videoEnabled: boolean; audioEnabled: boolean; videoDeviceId?: string; audioDeviceId?: string };

type Props = { roomId: string; meetingTitle?: string; defaultName?: string; onJoin: (opts: JoinOptions) => void };

export function JoinPrep({ roomId, meetingTitle, defaultName, onJoin }: Props) {
  const [copied, setCopied] = useState(false);
  const link = `${location.origin}/room/${roomId}`;
  async function copy() { try { await navigator.clipboard?.writeText(link); setCopied(true); setTimeout(() => setCopied(false), 1500); } catch { /* */ } }
  function submit(c: LocalUserChoices) {
    onJoin({ name: c.username, videoEnabled: c.videoEnabled, audioEnabled: c.audioEnabled, videoDeviceId: c.videoDeviceId, audioDeviceId: c.audioDeviceId });
  }
  return (
    <div className="prejoin-shell">
      <div className="prejoin-head"><Logo size={28} />{meetingTitle && <span className="muted">{meetingTitle}</span>}</div>
      <div data-lk-theme="default" className="prejoin-lk">
        <LkPreJoin onSubmit={submit} defaults={{ username: defaultName ?? "", videoEnabled: true, audioEnabled: true }} joinLabel="입장" userLabel="표시 이름" persistUserChoices />
      </div>
      <div className="invite-row"><span className="muted">초대:</span> <code>{link}</code>
        <button className="ghost-btn" onClick={copy}>{copied ? "복사됨 ✓" : "복사"}</button></div>
    </div>
  );
}
