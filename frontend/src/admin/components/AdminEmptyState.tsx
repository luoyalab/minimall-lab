import type { ReactNode } from "react";

type Props = {
  title: string;
  description?: string;
  action?: ReactNode;
};

export default function AdminEmptyState({ title, description, action }: Props) {
  return (
    <div className="admin-empty">
      <div className="admin-empty__icon" aria-hidden>
        ◇
      </div>
      <h4>{title}</h4>
      {description ? <p>{description}</p> : null}
      {action ? <div className="admin-empty__action">{action}</div> : null}
    </div>
  );
}
