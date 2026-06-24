import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { login } from "./api";
import { Logo } from "./components/Logo";

export default function LoginPage() {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string>();
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(undefined);
    setLoading(true);
    try {
      const identity = await login(username, password);
      localStorage.setItem("sm.identity", identity);
      navigate("/");
    } catch {
      setError("로그인에 실패했습니다.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="app-shell">
      <form className="card" onSubmit={handleSubmit} style={{ display: "grid", gap: 4 }}>
        <div style={{ display: "grid", placeItems: "center", marginBottom: 18 }}>
          <Logo size={32} />
          <p className="muted" style={{ margin: "10px 0 0", fontSize: 14 }}>사내 화상회의</p>
        </div>
        <div className="field">
          <label htmlFor="u">사용자명</label>
          <input id="u" className="input" placeholder="사용자명" value={username}
            onChange={(e) => setUsername(e.target.value)} required />
        </div>
        <div className="field">
          <label htmlFor="p">비밀번호</label>
          <input id="p" className="input" type="password" placeholder="비밀번호" value={password}
            onChange={(e) => setPassword(e.target.value)} required />
        </div>
        <button className="btn btn-primary" type="submit" disabled={loading} style={{ marginTop: 4 }}>
          {loading ? "로그인 중…" : "로그인"}
        </button>
        {error && <p className="error">{error}</p>}
      </form>
    </div>
  );
}
