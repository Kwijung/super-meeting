import { useCallback, useEffect, useRef, useState } from "react";
import { useDataChannel } from "@livekit/components-react";
import type { ReceivedDataMessage } from "@livekit/components-core";
import { REACTION_EMOJIS, buildReaction, parseReaction } from "./reactions";

const encoder = new TextEncoder();
const decoder = new TextDecoder();
const TTL_MS = 3000;

type FloatItem = { id: number; emoji: string; sender: string; x: number };

export function ReactionsOverlay({ identity }: { identity: string }) {
  const [items, setItems] = useState<FloatItem[]>([]);
  const nextId = useRef(0);
  const mounted = useRef(true);
  useEffect(() => () => { mounted.current = false; }, []);

  const spawn = useCallback((emoji: string, sender: string) => {
    const id = nextId.current++;
    const x = 10 + Math.random() * 80; // 10%~90% 가로 분산
    setItems((prev) => [...prev, { id, emoji, sender, x }]);
    setTimeout(() => {
      if (mounted.current) setItems((prev) => prev.filter((it) => it.id !== id));
    }, TTL_MS);
  }, []);

  const onMessage = useCallback((msg: ReceivedDataMessage) => {
    try {
      const parsed = parseReaction(JSON.parse(decoder.decode(msg.payload)));
      if (parsed) spawn(parsed.emoji, parsed.sender);
    } catch {
      /* 잘못된 payload 무시 */
    }
  }, [spawn]);

  const { send } = useDataChannel(onMessage);

  const react = useCallback((emoji: string) => {
    spawn(emoji, identity); // 본인 화면 즉시(LiveKit은 자기 publishData를 echo 안 함)
    try {
      send(encoder.encode(JSON.stringify(buildReaction(emoji, identity))), { reliable: true });
    } catch (err) {
      console.error("reaction send failed:", err);
    }
  }, [send, identity, spawn]);

  return (
    <div className="reactions-overlay">
      {items.map((it) => (
        <div key={it.id} className="reaction-float" style={{ left: `${it.x}%` }}>
          <span className="reaction-emoji">{it.emoji}</span>
          <span className="reaction-name">{it.sender}</span>
        </div>
      ))}
      <div className="reaction-bar" role="toolbar" aria-label="리액션">
        {REACTION_EMOJIS.map((e) => (
          <button key={e} type="button" className="reaction-btn" onClick={() => react(e)} aria-label={`${e} 리액션 보내기`}>
            {e}
          </button>
        ))}
      </div>
    </div>
  );
}
