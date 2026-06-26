import { useState, useCallback } from "react";
import { useDataChannel } from "@livekit/components-react";
import type { ReceivedDataMessage } from "@livekit/components-core";
import { startRecording, stopRecording } from "../api";
import { applyRecordingEvent, type RecordingState } from "../recording";

const decoder = new TextDecoder();
const initial: RecordingState = { isRecording: false, currentRecordingId: null, startedBy: null, refreshSignal: 0 };

export function useRecording(room: string, identity: string) {
  const [state, setState] = useState<RecordingState>(initial);
  const [actionInFlight, setActionInFlight] = useState(false);

  const onMsg = useCallback((msg: ReceivedDataMessage) => {
    try {
      const ev = JSON.parse(decoder.decode(msg.payload));
      if (typeof ev?.type === "string" && ev.type.startsWith("recording.")) setState((p) => applyRecordingEvent(p, ev));
    } catch { /* ignore */ }
  }, []);
  useDataChannel(onMsg);

  const start = useCallback(async () => {
    if (actionInFlight) return;
    setActionInFlight(true);
    try { await startRecording(room, identity); } catch (e) { console.error("startRecording failed:", e); } finally { setActionInFlight(false); }
  }, [actionInFlight, room, identity]);
  const stop = useCallback(async () => {
    if (actionInFlight) return;
    setActionInFlight(true);
    try { await stopRecording(room, identity); } catch (e) { console.error("stopRecording failed:", e); } finally { setActionInFlight(false); }
  }, [actionInFlight, room, identity]);

  return { recording: state.isRecording, startedBy: state.startedBy, refreshSignal: state.refreshSignal, actionInFlight, start, stop };
}
