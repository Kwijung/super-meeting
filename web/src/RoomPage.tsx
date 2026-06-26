import { useState, useEffect, useRef } from "react";
import { useParams, useNavigate } from "react-router-dom";
import { getMeeting, meetingToken, guestToken, type Meeting } from "./api";
import { MeetingRoom } from "./MeetingRoom";
import { Logo } from "./components/Logo";
import { JoinPrep, type JoinOptions } from "./PreJoin";

type State =
  | { phase: "checking" }
  | { phase: "notfound" }
  | { phase: "prejoin"; meeting: Meeting }
  | { phase: "loading-token" }
  | { phase: "token-error"; message: string }
  | { phase: "in-room"; token: string; identity: string; join: JoinOptions; title?: string }
  | { phase: "guest-left"; meeting: Meeting };

export default function RoomPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const identity = localStorage.getItem("sm.identity");

  const [state, setState] = useState<State>({ phase: "checking" });
  const unmountedRef = useRef(false);
  useEffect(() => {
    unmountedRef.current = false;
    return () => {
      unmountedRef.current = true;
    };
  }, []);

  // Step 1: verify meeting exists, then go to prejoin for both host and guest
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

      // Both host and guest go through prejoin
      setState({ phase: "prejoin", meeting });
    }

    init();
    return () => {
      cancelled = true;
    };
  }, [id]); // identity intentionally omitted — stable at mount; re-run only if id changes

  async function handleJoin(opts: JoinOptions) {
    if (!id) return;
    // Capture meeting title before transitioning away from prejoin phase
    const meetingTitle = state.phase === "prejoin" ? state.meeting.title : undefined;
    setState({ phase: "loading-token" });
    try {
      const token = identity ? await meetingToken(id, identity) : await guestToken(id, opts.name);
      setState({ phase: "in-room", token, identity: identity ?? opts.name, join: opts, title: meetingTitle });
    } catch (err) {
      setState({ phase: "token-error", message: err instanceof Error ? err.message : "입장 실패" });
    }
  }

  function handleLeave() {
    if (identity) {
      navigate("/");
    } else {
      // Guest: show "left the meeting" interstitial
      if (state.phase === "in-room") {
        // We need the meeting object; re-fetch it to carry on guest-left state
        if (!id) return;
        getMeeting(id)
          .then((meeting) => {
            if (!unmountedRef.current) setState({ phase: "guest-left", meeting });
          })
          .catch(() => {
            if (!unmountedRef.current) setState({ phase: "notfound" });
          });
      }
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

  if (state.phase === "guest-left") {
    const meeting = state.meeting;
    return (
      <div className="app-shell">
        <div className="card" style={{ textAlign: "center" }}>
          <Logo size={30} />
          <p style={{ margin: "14px 0 8px" }}>회의에서 나갔습니다.</p>
          <button
            className="btn-primary"
            style={{ marginBottom: 8 }}
            onClick={() => setState({ phase: "prejoin", meeting })}
          >
            다시 입장하기
          </button>
          <br />
          <a className="link" href="/">홈으로 돌아가기</a>
        </div>
      </div>
    );
  }

  if (state.phase === "prejoin") {
    return (
      <JoinPrep
        roomId={id!}
        meetingTitle={state.meeting.title}
        defaultName={identity ?? ""}
        onJoin={handleJoin}
      />
    );
  }

  // phase === "in-room"
  if (state.phase === "in-room") {
    return (
      <MeetingRoom
        token={state.token}
        room={id}
        identity={state.identity}
        title={state.title}
        join={state.join}
        onLeave={handleLeave}
      />
    );
  }

  // Fallback (should not be reached)
  return null;
}
