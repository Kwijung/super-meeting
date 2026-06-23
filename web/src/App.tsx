import { useState } from "react";
import { JoinForm } from "./JoinForm";
import { MeetingRoom } from "./MeetingRoom";
import { login, getToken } from "./api";

export default function App() {
  const [token, setToken] = useState<string | null>(null);
  const [error, setError] = useState<string>();
  const [loading, setLoading] = useState(false);

  async function handleJoin(room: string, username: string, password: string) {
    setError(undefined);
    setLoading(true);
    try {
      const identity = await login(username, password);
      const jwt = await getToken(room, identity);
      setToken(jwt);
    } catch (err) {
      console.error(err);
      setError("로그인 또는 토큰 발급에 실패했습니다.");
    } finally {
      setLoading(false);
    }
  }

  if (token) {
    return <MeetingRoom token={token} onLeave={() => setToken(null)} />;
  }
  return <JoinForm onJoin={handleJoin} error={error} loading={loading} />;
}
