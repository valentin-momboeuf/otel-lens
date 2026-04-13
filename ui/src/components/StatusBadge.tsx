interface Props {
  status: string;
}

const COLORS: Record<string, string> = {
  connected: "var(--green)",
  disconnected: "var(--red)",
};

export function StatusBadge({ status }: Props) {
  const color = COLORS[status] ?? "var(--text-muted)";
  return (
    <span
      style={{
        display: "inline-flex",
        alignItems: "center",
        gap: 5,
        fontSize: 12,
        fontWeight: 500,
        color,
      }}
    >
      <span
        style={{
          width: 7,
          height: 7,
          borderRadius: "50%",
          background: color,
          flexShrink: 0,
        }}
      />
      {status}
    </span>
  );
}
