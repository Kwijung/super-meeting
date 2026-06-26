import { useState, useCallback } from "react";
import { useDataChannel } from "@livekit/components-react";
import { REACTION_EMOJIS, buildReaction } from "../reactions";

const encoder = new TextEncoder();

export function ReactionsButton({ identity }: { identity: string }) {
  const [open, setOpen] = useState(false);
  const { send } = useDataChannel();
  const react = useCallback((emoji: string) => {
    try { send(encoder.encode(JSON.stringify(buildReaction(emoji, identity))), { reliable: true }); } catch (e) { console.error("reaction send failed:", e); }
    window.dispatchEvent(new CustomEvent("sm-reaction-self", { detail: { emoji, sender: identity } }));
    setOpen(false);
  }, [send, identity]);
  return (
    <div className="ctrl-pop-wrap">
      {open && (
        <div className="react-pop" role="menu">
          {REACTION_EMOJIS.map((e) => (
            <button key={e} className="react-pop-btn" onClick={() => react(e)} aria-label={`${e} 보내기`}>{e}</button>
          ))}
        </div>
      )}
      <button className={"ctrl" + (open ? " on" : "")} onClick={() => setOpen((o) => !o)}>
        <span className="ic">😀</span><span className="t">리액션</span>
      </button>
    </div>
  );
}
