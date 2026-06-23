import { useState } from "react";

type Props = {
  onJoin: (room: string, username: string, password: string) => void;
  error?: string;
  loading?: boolean;
};

export function JoinForm({ onJoin, error, loading }: Props) {
  const [room, setRoom] = useState("");
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");

  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        onJoin(room, username, password);
      }}
      style={{ display: "grid", gap: 8, maxWidth: 320, margin: "10vh auto" }}
    >
      <h1>super-meeting</h1>
      <input placeholder="회의방 이름" value={room} onChange={(e) => setRoom(e.target.value)} required />
      <input placeholder="사용자명" value={username} onChange={(e) => setUsername(e.target.value)} required />
      <input placeholder="비밀번호" type="password" value={password} onChange={(e) => setPassword(e.target.value)} required />
      <button type="submit" disabled={loading}>{loading ? "참가 중…" : "참가"}</button>
      {error && <p style={{ color: "crimson" }}>{error}</p>}
    </form>
  );
}
