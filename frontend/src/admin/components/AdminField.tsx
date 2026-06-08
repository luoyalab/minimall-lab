import type { InputHTMLAttributes, ReactNode } from "react";

type Props = InputHTMLAttributes<HTMLInputElement> & {
  label: string;
  hint?: ReactNode;
  wide?: boolean;
};

export default function AdminField({ label, hint, wide, className = "", ...inputProps }: Props) {
  return (
    <label className={`admin-field ${wide ? "admin-field--wide" : ""}`.trim()}>
      <span className="admin-field__label">{label}</span>
      <input className={`admin-field__input ${className}`.trim()} {...inputProps} />
      {hint ? <span className="admin-field__hint">{hint}</span> : null}
    </label>
  );
}
