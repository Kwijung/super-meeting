import { useState } from "react";
import { JoinForm } from "./JoinForm";
import { MeetingRoom } from "./MeetingRoom";
import { login, getToken } from "./api";

type Session = {
  token: string;
  room: string;
  identity: string;
};

export default function App() {
  const [session, setSession] = useState<Session | null>(null);
  const [error, setError] = useState<string>();
  const [loading, setLoading] = useState(false);

  async function handleJoin(room: string, username: string, password: string) {
    setError(undefined);
    setLoading(true);
    try {
      const identity = await login(username, password);
      const token = await getToken(room, identity);
      setSession({ token, room, identity });
    } catch (err) {
      console.error(err);
      setError("로그인 또는 토큰 발급에 실패했습니다.");
    } finally {
      setLoading(false);
    }
  }

  if (session) {
    return (
      <MeetingRoom
        token={session.token}
        room={session.room}
        identity={session.identity}
        onLeave={() => setSession(null)}
      />
    );
  }
  return <JoinForm onJoin={handleJoin} error={error} loading={loading} />;
}
