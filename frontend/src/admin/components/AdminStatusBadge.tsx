type Tone = "success" | "warning" | "neutral" | "danger";

type Props = {
  label: string;
  tone?: Tone;
};

export default function AdminStatusBadge({ label, tone = "neutral" }: Props) {
  return <span className={`admin-badge admin-badge--${tone}`}>{label}</span>;
}
