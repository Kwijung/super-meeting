import { useState, useEffect } from "react";
import { useNavigate } from "react-router-dom";
import { createMeeting, listMeetings, type Meeting } from "./api";
import { Logo } from "./components/Logo";

/** Extract room id from a full link or treat as raw id. */
export function parseRoomId(input: string): string {
  const trimmed = input.trim();
  const match = trimmed.match(/\/room\/([^/?#]+)/);
  return match ? match[1] : trimmed;
}

export default function LandingPage() {
  const navigate = useNavigate();
  const rawIdentity = localStorage.getItem("sm.identity");
  const identity = rawIdentity ?? "";

  const [title, setTitle] = useState("");
  const [creating, setCreating] = useState(false);
  const [createError, setCreateError] = useState<string>();
  const [shareLink, setShareLink] = useState<string>();
  const [created, setCreated] = useState<Meeting | null>(null);

  const [joinInput, setJoinInput] = useState("");

  const [meetings, setMeetings] = useState<Meeting[]>([]);
  const [meetingsError, setMeetingsError] = useState(false);

  useEffect(() => {
    // Guard: shouldn't happen behind RequireAuth, but be safe
    if (!rawIdentity) {
      navigate("/login");
      return;
    }
    listMeetings(identity)
      .then(setMeetings)
      .catch((err) => {
        console.error("listMeetings failed:", err);
        setMeetingsError(true);
      });
  }, [identity, rawIdentity, navigate]);

  async function handleCreate(e: React.FormEvent) {
    e.preventDefault();
    setCreateError(undefined);
    setShareLink(undefined);
    setCreating(true);
    try {
      const m = await createMeeting(identity, title.trim() || undefined);
      const link = `${location.origin}/room/${m.id}`;
      setShareLink(link);
      setCreated(m);
      // 클립보드 복사는 best-effort: 권한 없음/비보안 컨텍스트에서 실패해도
      // 회의 생성 자체는 성공이므로 이동을 막거나 에러로 처리하지 않는다.
      try {
        await navigator.clipboard?.writeText(link);
      } catch {
        /* 클립보드 미지원/거부 — 링크는 화면에 표시되므로 수동 복사 가능 */
      }
    } catch {
      setCreateError("회의 만들기에 실패했습니다.");
    } finally {
      setCreating(false);
    }
  }

  function handleJoin(e: React.FormEvent) {
    e.preventDefault();
    const id = parseRoomId(joinInput);
    if (!id) return;
    navigate(`/room/${id}`);
  }

  function handleLogout() {
    localStorage.removeItem("sm.identity");
    navigate("/login");
  }

  return (
    <div>
      <header className="topbar">
        <Logo size={26} />
        <button className="btn" onClick={handleLogout}>로그아웃</button>
      </header>

      <main style={{ maxWidth: 720, margin: "0 auto", padding: "32px 24px", display: "grid", gap: 24, width: "100%" }}>
        {/* 회의 만들기 */}
        <section className="card">
          <h2 className="section-title">회의 만들기</h2>
          {created ? (
            <div>
              <p className="muted">회의가 생성되었습니다.</p>
              <p style={{ margin: "8px 0" }}>공유 링크: <a className="link code" href={shareLink}>{shareLink}</a></p>
              <div style={{ display: "flex", gap: 8, marginTop: 12 }}>
                <button className="btn btn-primary" onClick={() => navigate(`/room/${created.id}`)}>회의 시작</button>
                <button className="btn" onClick={() => { navigator.clipboard?.writeText(shareLink!).catch(() => {}); }}>링크 복사</button>
                <button className="btn" onClick={() => { setCreated(null); setShareLink(undefined); setTitle(""); }}>새로 만들기</button>
              </div>
            </div>
          ) : (
            <>
              <form onSubmit={handleCreate} style={{ display: "flex", gap: 8 }}>
                <input
                  className="input"
                  placeholder="제목 (선택)"
                  value={title}
                  onChange={(e) => setTitle(e.target.value)}
                />
                <button className="btn btn-primary" type="submit" disabled={creating}>만들기</button>
              </form>
              {createError && <p className="error">{createError}</p>}
            </>
          )}
        </section>

        {/* 참가 */}
        <section className="card">
          <h2 className="section-title">참가</h2>
          <form onSubmit={handleJoin} style={{ display: "flex", gap: 8 }}>
            <input
              className="input"
              placeholder="회의 ID 또는 링크"
              value={joinInput}
              onChange={(e) => setJoinInput(e.target.value)}
            />
            <button className="btn" type="submit">참가</button>
          </form>
        </section>

        {/* 내 기록 */}
        <section className="card">
          <h2 className="section-title">내 기록</h2>
          {meetingsError || meetings.length === 0 ? (
            <p className="muted">회의가 없습니다.</p>
          ) : (
            meetings.map((m) => (
              <div
                key={m.id}
                style={{ display: "flex", alignItems: "center", gap: 12, padding: "10px 0", borderBottom: "1px solid var(--border)" }}
              >
                <b>{m.title || "(제목 없음)"}</b>
                <span className="code">{m.id}</span>
                <span className="muted" style={{ fontSize: 13 }}>
                  {m.createdAt && new Date(m.createdAt).toLocaleString("ko-KR")}
                </span>
                <button className="btn" style={{ marginLeft: "auto" }} onClick={() => navigate(`/room/${m.id}`)}>열기</button>
              </div>
            ))
          )}
        </section>
      </main>
    </div>
  );
}
