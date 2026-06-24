import { useState, useEffect, useRef } from "react";
import { useParams, useNavigate, Link } from "react-router-dom";
import { getMeeting, meetingToken, guestToken, type Meeting } from "./api";
import { MeetingRoom } from "./MeetingRoom";

type State =
  | { phase: "checking" }
  | { phase: "notfound" }
  | { phase: "guest-form"; meeting: Meeting; error?: string; submitting?: boolean }
  | { phase: "loading-token" }
  | { phase: "token-error"; message: string }
  | { phase: "in-room"; token: string; identity: string }
  | { phase: "guest-left" };

export default function RoomPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const identity = localStorage.getItem("sm.identity");

  const [state, setState] = useState<State>({ phase: "checking" });
  const [guestName, setGuestName] = useState("");
  const submittingRef = useRef(false);
  const unmountedRef = useRef(false);
  useEffect(() => {
    unmountedRef.current = false;
    return () => {
      unmountedRef.current = true;
    };
  }, []);

  // Step 1: verify meeting exists, then branch on host vs guest
  useEffect(() => {
    if (!id) {
      setState({ phase: "notfound" });
      return;
    }

    let cancelled = false;

    async function init() {
      setState({ phase: "checking" });
      let meeting: Meeting;
      try {
        meeting = await getMeeting(id!);
      } catch {
        if (!cancelled) setState({ phase: "notfound" });
        return;
      }

      if (cancelled) return;

      if (identity) {
        // Host path: fetch token immediately
        setState({ phase: "loading-token" });
        try {
          const token = await meetingToken(id!, identity);
          if (!cancelled) setState({ phase: "in-room", token, identity });
        } catch (err) {
          if (!cancelled)
            setState({
              phase: "token-error",
              message: err instanceof Error ? err.message : "토큰 오류",
            });
        }
      } else {
        // Guest path: show name-entry form
        if (!cancelled) setState({ phase: "guest-form", meeting });
      }
    }

    init();
    return () => {
      cancelled = true;
    };
  }, [id]); // identity intentionally omitted — stable at mount; re-run only if id changes

  async function handleGuestSubmit(e: React.FormEvent) {
    e.preventDefault();
    const name = guestName.trim();
    if (!name || !id) return;

    // In-flight guard: bail if a submit is already in progress
    if (submittingRef.current) return;
    submittingRef.current = true;

    // Clear previous inline error and mark submitting in UI
    setState((prev) =>
      prev.phase === "guest-form"
        ? { ...prev, error: undefined, submitting: true }
        : prev
    );

    try {
      const token = await guestToken(id, name);
      setState((prev) =>
        prev.phase === "guest-form"
          ? { phase: "in-room", token, identity: name }
          : prev
      );
    } catch (err) {
      setState((prev) =>
        prev.phase === "guest-form"
          ? {
              ...prev,
              submitting: false,
              error: err instanceof Error ? err.message : "입장에 실패했습니다.",
            }
          : prev
      );
    } finally {
      submittingRef.current = false;
    }
  }

  function handleLeave() {
    if (identity) {
      navigate("/");
    } else {
      setState({ phase: "guest-left" });
    }
  }

  // --- Render ---

  if (!id || state.phase === "notfound") {
    return (
      <div style={{ display: "grid", gap: 8, maxWidth: 320, margin: "10vh auto" }}>
        <p>회의를 찾을 수 없습니다.</p>
        <Link to="/">홈으로 돌아가기</Link>
      </div>
    );
  }

  if (state.phase === "checking" || state.phase === "loading-token") {
    const msg = state.phase === "checking" ? "확인 중…" : "연결 중…";
    return (
      <div style={{ display: "grid", gap: 8, maxWidth: 320, margin: "10vh auto" }}>
        <p>{msg}</p>
      </div>
    );
  }

  if (state.phase === "token-error") {
    return (
      <div style={{ display: "grid", gap: 8, maxWidth: 320, margin: "10vh auto" }}>
        <p style={{ color: "crimson" }}>{state.message}</p>
        <Link to="/">홈으로 돌아가기</Link>
      </div>
    );
  }

  if (state.phase === "guest-form") {
    const meetingTitle = state.meeting.title || state.meeting.id;
    return (
      <form
        onSubmit={handleGuestSubmit}
        style={{ display: "grid", gap: 8, maxWidth: 320, margin: "10vh auto" }}
      >
        <h1 style={{ margin: 0 }}>super-meeting</h1>
        <p style={{ margin: 0, color: "#555" }}>{meetingTitle}</p>
        <input
          placeholder="이름을 입력하세요"
          value={guestName}
          onChange={(e) => setGuestName(e.target.value)}
          required
          autoFocus
        />
        <button type="submit" disabled={!guestName.trim() || !!state.submitting}>
          입장
        </button>
        {state.error && <p style={{ color: "crimson" }}>{state.error}</p>}
      </form>
    );
  }

  if (state.phase === "guest-left") {
    return (
      <div style={{ display: "grid", gap: 8, maxWidth: 320, margin: "10vh auto" }}>
        <p>회의에서 나갔습니다.</p>
        <button
          onClick={() => {
            // Re-show the name form; we need the meeting object — re-fetch
            setState({ phase: "checking" });
            getMeeting(id)
              .then((meeting) => {
                if (!unmountedRef.current)
                  setState({ phase: "guest-form", meeting });
              })
              .catch(() => {
                if (!unmountedRef.current) setState({ phase: "notfound" });
              });
          }}
        >
          다시 입장하기
        </button>
        <Link to="/">홈으로 돌아가기</Link>
      </div>
    );
  }

  // phase === "in-room"
  return (
    <MeetingRoom
      token={state.token}
      room={id}
      identity={state.identity}
      onLeave={handleLeave}
    />
  );
}
