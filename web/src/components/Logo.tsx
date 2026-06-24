type Props = { size?: number; variant?: "full" | "mark" };

export function Logo({ size = 28, variant = "full" }: Props) {
  const mark = (
    <svg width={size} height={size} viewBox="0 0 40 40" aria-hidden="true" style={{ flexShrink: 0 }}>
      <rect x="7" y="10" width="19" height="19" rx="6" fill="var(--accent)" />
      <rect x="15" y="14" width="19" height="19" rx="6" fill="none" stroke="var(--accent)" strokeWidth="2.6" />
    </svg>
  );
  if (variant === "mark") return mark;
  return (
    <span className="brand" aria-label="super meeting">
      {mark}
      <span style={{ fontSize: size * 0.64, fontWeight: 700, letterSpacing: "-0.01em", color: "currentColor" }}>
        super meeting
      </span>
    </span>
  );
}
