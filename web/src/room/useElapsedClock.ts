import { useEffect, useState } from "react";
import { formatElapsed } from "./elapsed";

/** Ticks every second and returns the elapsed time since startMs as a formatted string. */
export function useElapsedClock(startMs: number): string {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(t);
  }, []);
  return formatElapsed((now - startMs) / 1000);
}
