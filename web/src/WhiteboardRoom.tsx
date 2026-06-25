import { useCallback, useEffect, useRef, useState } from "react";
import { useDataChannel } from "@livekit/components-react";
import type { ReceivedDataMessage } from "@livekit/components-core";
import {
  applyWhiteboardEvent, strokeEvent, clearEvent, eraseEvent, snapshotEvent, snapshotRequestEvent,
  WB_COLORS, type Element,
} from "./whiteboard";
import { WhiteboardCanvas } from "./WhiteboardCanvas";

const encoder = new TextEncoder();
const decoder = new TextDecoder();

export function Whiteboard() {
  const [open, setOpen] = useState(false);
  const [elements, setElements] = useState<Element[]>([]);
  const [color, setColor] = useState<string>(WB_COLORS[1]); // 블루
  const myStrokeIds = useRef<string[]>([]);
  const snapshotApplied = useRef(false);
  const elementsRef = useRef<Element[]>([]);
  const sendRef = useRef<((ev: unknown) => void) | null>(null);

  useEffect(() => { elementsRef.current = elements; }, [elements]);

  const pub = useCallback((ev: unknown) => { sendRef.current?.(ev); }, []);

  const onMessage = useCallback((msg: ReceivedDataMessage) => {
    let event: unknown;
    try { event = JSON.parse(decoder.decode(msg.payload)); } catch { return; }
    const t = (event as { type?: unknown })?.type;
    if (typeof t !== "string" || !t.startsWith("whiteboard.")) return;
    if (t === "whiteboard.snapshot.request") {
      pub(snapshotEvent(elementsRef.current)); // 현재 보드로 응답(요청자가 첫 응답만 적용)
      return;
    }
    if (t === "whiteboard.snapshot") {
      if (snapshotApplied.current) return;
      snapshotApplied.current = true;
    }
    setElements((prev) => applyWhiteboardEvent(prev, event));
  }, [pub]);

  const { send } = useDataChannel(onMessage);
  useEffect(() => {
    sendRef.current = (ev: unknown) => {
      try { send(encoder.encode(JSON.stringify(ev)), { reliable: true }); }
      catch (err) { console.error("whiteboard send failed:", err); }
    };
  }, [send]);

  useEffect(() => { pub(snapshotRequestEvent()); }, [pub]); // 마운트 시 늦참 요청

  const handleStroke = useCallback((el: Element) => {
    myStrokeIds.current.push(el.id);
    setElements((prev) => applyWhiteboardEvent(prev, strokeEvent(el)));
    pub(strokeEvent(el));
  }, [pub]);

  const handleClear = useCallback(() => { setElements([]); pub(clearEvent()); }, [pub]);

  const handleUndo = useCallback(() => {
    const id = myStrokeIds.current.pop();
    if (!id) return;
    setElements((prev) => applyWhiteboardEvent(prev, eraseEvent(id)));
    pub(eraseEvent(id));
  }, [pub]);

  return (
    <>
      <button className="wb-toggle" type="button" onClick={() => setOpen((o) => !o)}>
        {open ? "화이트보드 닫기" : "화이트보드"}
      </button>
      {open && (
        <div className="wb-panel">
          <div className="wb-toolbar">
            {WB_COLORS.map((c) => (
              <button key={c} type="button"
                className={"wb-swatch" + (c === color ? " active" : "")}
                style={{ background: c }} onClick={() => setColor(c)} aria-label={`색상 ${c}`} />
            ))}
            <span className="wb-sep" />
            <button className="wb-tool" type="button" onClick={handleUndo}>실행취소</button>
            <button className="wb-tool" type="button" onClick={handleClear}>전체 지우기</button>
          </div>
          <div className="wb-canvas-wrap">
            <WhiteboardCanvas elements={elements} color={color} enabled onStroke={handleStroke} />
          </div>
        </div>
      )}
    </>
  );
}
