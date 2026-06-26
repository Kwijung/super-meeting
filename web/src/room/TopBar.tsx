import { Logo } from "../components/Logo";
import { useElapsedClock } from "./useElapsedClock";
import type { ViewMode } from "./viewMode";

type Props = {
  title?: string;
  startMs: number;
  recording: boolean;
  view: ViewMode;
  onView: (v: ViewMode) => void;
  onShowRecordings: () => void;
  onCopyInvite: () => void;
  copied: boolean;
};

export function TopBar({ title, startMs, recording, view, onView, onShowRecordings, onCopyInvite, copied }: Props) {
  const elapsed = useElapsedClock(startMs);
  return (
    <header className="topbar-room">
      <Logo size={24} variant="full" />
      {title && <span className="tb-title">· {title}</span>}
      <span className="tb-clock">{elapsed}</span>
      {recording && (
        <button className="tb-rec" onClick={onShowRecordings} title="녹화 목록/다시보기">
          <span className="tb-rec-dot" /> 녹화 중
        </button>
      )}
      {!recording && (
        <button className="tb-rec-link" onClick={onShowRecordings}>다시보기</button>
      )}
      <div className="seg" role="tablist" aria-label="보기 모드">
        <button className={view === "gallery" ? "on" : ""} onClick={() => onView("gallery")}>갤러리</button>
        <button className={view === "speaker" ? "on" : ""} onClick={() => onView("speaker")}>발표자</button>
      </div>
      <button className="ghost-btn" onClick={onCopyInvite}>{copied ? "복사됨 ✓" : "🔗 초대 링크"}</button>
    </header>
  );
}
