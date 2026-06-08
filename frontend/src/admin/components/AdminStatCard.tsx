type Props = {
  label: string;
  value: string | number;
  hint?: string;
  accent?: "blue" | "green" | "amber" | "slate";
};

export default function AdminStatCard({ label, value, hint, accent = "blue" }: Props) {
  return (
    <article className={`admin-stat-card admin-stat-card--${accent}`}>
      <p className="admin-stat-card__label">{label}</p>
      <p className="admin-stat-card__value">{value}</p>
      {hint ? <p className="admin-stat-card__hint">{hint}</p> : null}
    </article>
  );
}
