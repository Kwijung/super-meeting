/**
 * recording.ts – Recording type and pure event reducer for data-channel events.
 *
 * Handles recording.started / recording.ready events from the data channel.
 * Chat events (message.*, reaction.*) are intentionally ignored — pass-through.
 */

export type Recording = {
  id: string;
  room: string;
  status: string;
  startedBy: string;
  startedAt: string;
  endedAt?: string;
  durationSeconds?: number;
};

export type RecordingState = {
  isRecording: boolean;
  currentRecordingId: string | null;
  startedBy: string | null;
  /** Monotonically increasing counter; bumped on each recording.ready event to trigger list refresh. */
  refreshSignal: number;
  /** ID of the most recently ready recording (set by recording.ready). */
  lastReadyId?: string;
};

/**
 * applyRecordingEvent folds a single data-channel event into the recording state.
 * Pure function — never mutates inputs.
 *
 * Supported event types:
 *   recording.started – marks isRecording=true, captures id + startedBy
 *   recording.ready   – marks isRecording=false, bumps refreshSignal, captures lastReadyId
 *   <any other>       – returns state unchanged (same reference)
 */
export function applyRecordingEvent(state: RecordingState, event: unknown): RecordingState {
  if (!event || typeof event !== "object") return state;
  const { type, data } = event as { type?: unknown; data?: unknown };
  if (typeof type !== "string" || !data || typeof data !== "object") return state;

  switch (type) {
    case "recording.started": {
      const d = data as Record<string, unknown>;
      return {
        ...state,
        isRecording: true,
        currentRecordingId: (d["id"] as string) ?? null,
        startedBy: (d["startedBy"] as string) ?? null,
      };
    }
    case "recording.ready": {
      const d = data as Record<string, unknown>;
      return {
        ...state,
        isRecording: false,
        currentRecordingId: null,
        refreshSignal: state.refreshSignal + 1,
        lastReadyId: (d["id"] as string) ?? undefined,
      };
    }
    default:
      return state;
  }
}
