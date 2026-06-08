import type { PropsWithChildren, ReactNode } from "react";

type Props = PropsWithChildren<{
  title?: string;
  description?: ReactNode;
  footer?: ReactNode;
  className?: string;
}>;

export default function AdminPanel({ title, description, footer, className = "", children }: Props) {
  return (
    <section className={`admin-panel ${className}`.trim()}>
      {title ? (
        <header className="admin-panel__head">
          <h3>{title}</h3>
          {description ? <p>{description}</p> : null}
        </header>
      ) : null}
      <div className="admin-panel__body">{children}</div>
      {footer ? <footer className="admin-panel__foot">{footer}</footer> : null}
    </section>
  );
}
