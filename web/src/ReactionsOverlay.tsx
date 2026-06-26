import { useCallback, useEffect, useRef, useState } from "react";
import { useDataChannel } from "@livekit/components-react";
import type { ReceivedDataMessage } from "@livekit/components-core";
import { parseReaction } from "./reactions";

const decoder = new TextDecoder();
const TTL_MS = 3000;

type FloatItem = { id: number; emoji: string; sender: string; x: number };

export function ReactionsOverlay({ identity: _identity }: { identity: string }) {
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

  useDataChannel(onMessage);

  useEffect(() => {
    const h = (e: Event) => { const d = (e as CustomEvent).detail; if (d?.emoji && d?.sender) spawn(d.emoji, d.sender); };
    window.addEventListener("sm-reaction-self", h);
    return () => window.removeEventListener("sm-reaction-self", h);
  }, [spawn]);

  return (
    <div className="reactions-overlay">
      {items.map((it) => (
        <div key={it.id} className="reaction-float" style={{ left: `${it.x}%` }}>
          <span className="reaction-emoji">{it.emoji}</span>
          <span className="reaction-name">{it.sender}</span>
        </div>
      ))}
    </div>
  );
}
