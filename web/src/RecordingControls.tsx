import { useState, useEffect, useCallback, useRef } from "react";
import { useDataChannel } from "@livekit/components-react";
import type { ReceivedDataMessage } from "@livekit/components-core";
import {
  startRecording,
  stopRecording,
  listRecordings,
  getPlaybackURL,
} from "./api";
import { applyRecordingEvent, type RecordingState, type Recording } from "./recording";

const decoder = new TextDecoder();

const initialState: RecordingState = {
  isRecording: false,
  currentRecordingId: null,
  startedBy: null,
  refreshSignal: 0,
};

type Props = {
  room: string;
  identity: string;
};

export function RecordingControls({ room, identity }: Props) {
  const [recState, setRecState] = useState<RecordingState>(initialState);
  const [recordings, setRecordings] = useState<Recording[]>([]);
  const [loadingList, setLoadingList] = useState(false);
  const [actionInFlight, setActionInFlight] = useState(false);
  const [playbackUrl, setPlaybackUrl] = useState<string | null>(null);
  const [playbackId, setPlaybackId] = useState<string | null>(null);
  const prevRefreshSignal = useRef(0);
  const mountedRef = useRef(true);

  // Unmount guard
  useEffect(() => {
    return () => {
      mountedRef.current = false;
    };
  }, []);

  // Load recordings list
  const refreshList = useCallback(() => {
    setLoadingList(true);
    listRecordings(room)
      .then((recs) => {
        if (mountedRef.current) setRecordings(recs);
      })
      .catch(console.error)
      .finally(() => {
        if (mountedRef.current) setLoadingList(false);
      });
  }, [room]);

  // Initial load
  useEffect(() => {
    refreshList();
  }, [refreshList]);

  // Refresh when recording.ready arrives (refreshSignal bumped)
  useEffect(() => {
    if (recState.refreshSignal > prevRefreshSignal.current) {
      prevRefreshSignal.current = recState.refreshSignal;
      refreshList();
    }
  }, [recState.refreshSignal, refreshList]);

  // Subscribe to LiveKit data channel — only process recording.* events
  const handleDataMessage = useCallback((msg: ReceivedDataMessage) => {
    try {
      const event = JSON.parse(decoder.decode(msg.payload));
      // Only handle recording.* events; chat events are ignored here
      if (
        typeof event?.type === "string" &&
        event.type.startsWith("recording.")
      ) {
        setRecState((prev) => applyRecordingEvent(prev, event));
      }
    } catch {
      // ignore malformed payloads
    }
  }, []);

  useDataChannel(handleDataMessage);

  const handleStart = useCallback(async () => {
    if (actionInFlight) return;
    setActionInFlight(true);
    try {
      await startRecording(room, identity);
    } catch (err) {
      console.error("startRecording failed:", err);
    } finally {
      setActionInFlight(false);
    }
  }, [actionInFlight, room, identity]);

  const handleStop = useCallback(async () => {
    if (actionInFlight) return;
    setActionInFlight(true);
    try {
      await stopRecording(room, identity);
    } catch (err) {
      console.error("stopRecording failed:", err);
    } finally {
      setActionInFlight(false);
    }
  }, [actionInFlight, room, identity]);

  const handlePlay = useCallback((id: string) => {
    (async () => {
      try {
        const url = await getPlaybackURL(id);
        if (mountedRef.current) {
          setPlaybackUrl(url);
          setPlaybackId(id);
        }
      } catch (err) {
        console.error("getPlaybackURL failed:", err);
      }
    })();
  }, []);

  const handleOpenTab = useCallback(async (id: string) => {
    try {
      const url = await getPlaybackURL(id);
      window.open(url, "_blank", "noopener,noreferrer");
    } catch (err) {
      console.error("getPlaybackURL failed:", err);
    }
  }, []);

  function formatDuration(seconds?: number): string {
    if (seconds == null) return "—";
    const m = Math.floor(seconds / 60);
    const s = seconds % 60;
    return `${m}:${String(s).padStart(2, "0")}`;
  }

  function formatDate(iso: string): string {
    return new Date(iso).toLocaleString("ko-KR", {
      year: "numeric",
      month: "2-digit",
      day: "2-digit",
      hour: "2-digit",
      minute: "2-digit",
    });
  }

  return (
    <div
      style={{
        display: "flex",
        flexDirection: "column",
        width: 280,
        height: "100%",
        background: "var(--room-surface)",
        color: "var(--room-text)",
        fontFamily: "sans-serif",
        fontSize: 14,
        borderLeft: "1px solid var(--room-border)",
        overflow: "hidden",
      }}
    >
      {/* Header */}
      <div
        style={{
          padding: "12px 16px",
          fontWeight: 600,
          borderBottom: "1px solid var(--room-border)",
          flexShrink: 0,
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
        }}
      >
        <span>녹화</span>
        {/* Recording indicator */}
        {recState.isRecording && (
          <span
            style={{
              display: "flex",
              alignItems: "center",
              gap: 6,
              color: "var(--rec)",
              fontSize: 13,
              fontWeight: 600,
            }}
          >
            <span
              style={{
                width: 8,
                height: 8,
                borderRadius: "50%",
                background: "var(--rec)",
                animation: "pulse 1.2s ease-in-out infinite",
              }}
            />
            녹화 중
          </span>
        )}
      </div>

      {/* Controls */}
      <div
        style={{
          padding: "12px 16px",
          borderBottom: "1px solid var(--room-border)",
          flexShrink: 0,
          display: "flex",
          flexDirection: "column",
          gap: 8,
        }}
      >
        {recState.isRecording ? (
          <button
            onClick={handleStop}
            disabled={actionInFlight}
            style={{
              background: "var(--rec)",
              border: "none",
              borderRadius: 4,
              color: "#fff",
              cursor: actionInFlight ? "not-allowed" : "pointer",
              padding: "8px 12px",
              fontWeight: 600,
              fontSize: 13,
              opacity: actionInFlight ? 0.6 : 1,
            }}
          >
            녹화 중지
          </button>
        ) : (
          <button
            onClick={handleStart}
            disabled={actionInFlight}
            style={{
              background: "var(--accent)",
              border: "none",
              borderRadius: 4,
              color: "#fff",
              cursor: actionInFlight ? "not-allowed" : "pointer",
              padding: "8px 12px",
              fontWeight: 600,
              fontSize: 13,
              opacity: actionInFlight ? 0.6 : 1,
            }}
          >
            녹화 시작
          </button>
        )}
        {recState.isRecording && recState.startedBy && (
          <div style={{ fontSize: 12, color: "#8b95a4" }}>
            {recState.startedBy} 님이 녹화 중
          </div>
        )}
      </div>

      {/* Playback video (shown when a recording is selected) */}
      {playbackUrl && (
        <div
          style={{
            padding: "8px 16px",
            borderBottom: "1px solid var(--room-border)",
            flexShrink: 0,
          }}
        >
          <div
            style={{
              display: "flex",
              alignItems: "center",
              justifyContent: "space-between",
              marginBottom: 6,
              fontSize: 12,
              color: "#8b95a4",
            }}
          >
            <span>다시보기</span>
            <button
              onClick={() => { setPlaybackUrl(null); setPlaybackId(null); }}
              style={{
                background: "transparent",
                border: "none",
                color: "#8b95a4",
                cursor: "pointer",
                fontSize: 16,
                lineHeight: 1,
                padding: 0,
              }}
              title="닫기"
            >
              ×
            </button>
          </div>
          <video
            src={playbackUrl}
            controls
            style={{
              width: "100%",
              borderRadius: 4,
              background: "#000",
              maxHeight: 160,
            }}
          />
        </div>
      )}

      {/* Recordings list */}
      <div
        style={{
          flex: 1,
          overflowY: "auto",
          padding: "8px 0",
        }}
      >
        <div
          style={{
            padding: "4px 16px 8px",
            fontSize: 12,
            color: "#8b95a4",
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
          }}
        >
          <span>녹화 목록</span>
          <button
            onClick={refreshList}
            disabled={loadingList}
            style={{
              background: "transparent",
              border: "none",
              color: "#8b95a4",
              cursor: "pointer",
              fontSize: 12,
              padding: 0,
            }}
            title="새로고침"
          >
            {loadingList ? "…" : "↻"}
          </button>
        </div>

        {recordings.length === 0 && !loadingList && (
          <div
            style={{
              padding: "8px 16px",
              color: "#8b95a4",
              fontStyle: "italic",
              fontSize: 13,
            }}
          >
            녹화 없음
          </div>
        )}

        {recordings.map((rec) => (
          <div
            key={rec.id}
            style={{
              padding: "6px 16px",
              borderBottom: "1px solid var(--room-border)",
              display: "flex",
              flexDirection: "column",
              gap: 2,
              background: playbackId === rec.id ? "var(--room-bg)" : "transparent",
            }}
          >
            <div
              style={{
                display: "flex",
                alignItems: "center",
                justifyContent: "space-between",
              }}
            >
              <span style={{ fontSize: 12, color: "var(--room-text)" }}>
                {formatDate(rec.startedAt)}
              </span>
              <span
                style={{
                  fontSize: 11,
                  color:
                    rec.status === "completed"
                      ? "#57f287"
                      : rec.status === "active" || rec.status === "stopping"
                      ? "var(--rec)"
                      : rec.status === "failed"
                      ? "#faa81a"
                      : "#8b95a4",
                  fontWeight: 600,
                }}
              >
                {rec.status === "completed"
                  ? "완료"
                  : rec.status === "active" || rec.status === "stopping"
                  ? "녹화 중"
                  : rec.status === "failed"
                  ? "실패"
                  : rec.status}
              </span>
            </div>
            <div style={{ fontSize: 11, color: "#8b95a4" }}>
              {rec.startedBy} · {formatDuration(rec.durationSeconds)}
            </div>
            {rec.status === "completed" && (
              <div style={{ display: "flex", gap: 6, marginTop: 4 }}>
                <button
                  onClick={() => handlePlay(rec.id)}
                  style={{
                    background: "var(--room-bg)",
                    border: "1px solid var(--room-border)",
                    borderRadius: 4,
                    color: "var(--room-text)",
                    cursor: "pointer",
                    padding: "3px 10px",
                    fontSize: 12,
                  }}
                >
                  재생
                </button>
                <button
                  onClick={() => handleOpenTab(rec.id)}
                  style={{
                    background: "transparent",
                    border: "1px solid var(--room-border)",
                    borderRadius: 4,
                    color: "#8b95a4",
                    cursor: "pointer",
                    padding: "3px 10px",
                    fontSize: 12,
                  }}
                >
                  새 탭
                </button>
              </div>
            )}
          </div>
        ))}
      </div>

      {/* Pulse animation for recording indicator */}
      <style>{`
        @keyframes pulse {
          0%, 100% { opacity: 1; }
          50% { opacity: 0.3; }
        }
      `}</style>
    </div>
  );
}
