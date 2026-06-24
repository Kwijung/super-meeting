import { useState, useEffect, useRef } from "react";
import { useParams, useNavigate } from "react-router-dom";
import { getMeeting, meetingToken, guestToken, type Meeting } from "./api";
import { MeetingRoom } from "./MeetingRoom";
import { Logo } from "./components/Logo";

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

  if (state.phase === "checking" || state.phase === "loading-token") {
    return (
      <div className="app-shell">
        <div className="card" style={{ textAlign: "center" }}>
          <Logo size={30} />
          <p className="muted" style={{ marginTop: 12 }}>연결 중…</p>
        </div>
      </div>
    );
  }

  if (!id || state.phase === "notfound") {
    return (
      <div className="app-shell">
        <div className="card" style={{ textAlign: "center" }}>
          <Logo size={30} />
          <p style={{ margin: "14px 0 8px" }}>회의를 찾을 수 없습니다.</p>
          <a className="link" href="/">홈으로 돌아가기</a>
        </div>
      </div>
    );
  }

  if (state.phase === "token-error") {
    return (
      <div className="app-shell">
        <div className="card" style={{ textAlign: "center" }}>
          <Logo size={30} />
          <p style={{ margin: "14px 0 8px" }}>{state.message || "입장에 실패했습니다."}</p>
          <a className="link" href="/">홈으로 돌아가기</a>
        </div>
      </div>
    );
  }

  if (state.phase === "guest-form") {
    return (
      <div className="app-shell">
        <form className="card" onSubmit={handleGuestSubmit}>
          <div style={{ display: "grid", placeItems: "center", marginBottom: 16 }}>
            <Logo size={30} />
            {state.meeting?.title && (
              <p className="muted" style={{ marginTop: 10 }}>{state.meeting.title}</p>
            )}
          </div>
          <div className="field">
            <label htmlFor="g">이름</label>
            <input
              id="g"
              className="input"
              placeholder="이름을 입력하세요"
              value={guestName}
              onChange={(e) => setGuestName(e.target.value)}
              autoFocus
              required
            />
          </div>
          {state.error && <p className="error">{state.error}</p>}
          <button className="btn btn-primary" type="submit" disabled={!guestName.trim() || !!state.submitting}>
            입장
          </button>
        </form>
      </div>
    );
  }

  if (state.phase === "guest-left") {
    return (
      <div className="app-shell">
        <div className="card" style={{ textAlign: "center" }}>
          <Logo size={30} />
          <p style={{ margin: "14px 0 12px" }}>회의에서 나갔습니다.</p>
          <button
            className="btn"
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
          <a className="link" href="/" style={{ display: "inline-block", marginTop: 12 }}>홈으로 돌아가기</a>
        </div>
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
