import { useState, useEffect, useCallback, useRef } from "react";
import { listRecordings, getPlaybackURL } from "../api";
import type { Recording } from "../recording";

function fmtDur(s?: number) { if (s == null) return "—"; const m = Math.floor(s / 60); return `${m}:${String(s % 60).padStart(2, "0")}`; }
function fmtDate(iso: string) { return new Date(iso).toLocaleString("ko-KR", { month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit" }); }

export function RecordingsPanel({ room, refreshSignal }: { room: string; refreshSignal: number }) {
  const [recs, setRecs] = useState<Recording[]>([]);
  const [loading, setLoading] = useState(false);
  const [url, setUrl] = useState<string | null>(null);
  const mounted = useRef(true);
  useEffect(() => () => { mounted.current = false; }, []);
  const refresh = useCallback(() => {
    setLoading(true);
    listRecordings(room).then((r) => { if (mounted.current) setRecs(r); }).catch(console.error).finally(() => { if (mounted.current) setLoading(false); });
  }, [room]);
  useEffect(() => { refresh(); }, [refresh, refreshSignal]);
  async function play(id: string) { try { const u = await getPlaybackURL(id); if (mounted.current) setUrl(u); } catch (e) { console.error(e); } }
  return (
    <div className="rec-panel">
      <div className="rec-head"><span>녹화 목록</span><button onClick={refresh}>{loading ? "…" : "↻"}</button></div>
      {url && <video src={url} controls className="rec-video" />}
      {recs.length === 0 && !loading && <p className="muted" style={{ padding: "8px 14px" }}>녹화 없음</p>}
      {recs.map((r) => (
        <div key={r.id} className="rec-item">
          <div><b>{fmtDate(r.startedAt)}</b> · <span className="muted">{r.startedBy} · {fmtDur(r.durationSeconds)}</span></div>
          {r.status === "completed" && <button className="ghost-btn" onClick={() => play(r.id)}>재생</button>}
          {r.status !== "completed" && <span className="muted">{r.status}</span>}
        </div>
      ))}
    </div>
  );
}
