import type { InputHTMLAttributes, Ref, TextareaHTMLAttributes } from "react";
import { cn } from "@/shared/lib/cn";

export interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  label?: string;
  hint?: string;
  error?: string;
  ref?: Ref<HTMLInputElement>;
}

export function Input({
  label,
  hint,
  error,
  className,
  id,
  ref,
  ...props
}: Readonly<InputProps>) {
  return (
    <div className="flex flex-col gap-1.5">
      {label ? (
        <label htmlFor={id} className="text-xs font-medium text-muted">
          {label}
        </label>
      ) : null}
      <input
        ref={ref}
        id={id}
        className={cn(
          "h-9 w-full rounded-xl border border-subtle bg-canvas px-3 text-sm text-ink placeholder:text-faint transition-colors focus:border-strong focus:outline-none disabled:opacity-50",
          error && "border-negative-border focus:border-negative",
          className,
        )}
        {...props}
      />
      {error ? (
        <span className="text-xs text-negative">{error}</span>
      ) : hint ? (
        <span className="text-xs text-faint">{hint}</span>
      ) : null}
    </div>
  );
}

export interface TextareaProps
  extends TextareaHTMLAttributes<HTMLTextAreaElement> {
  label?: string;
  error?: string;
  ref?: Ref<HTMLTextAreaElement>;
}

export function Textarea({
  label,
  error,
  className,
  id,
  ref,
  ...props
}: Readonly<TextareaProps>) {
  return (
    <div className="flex flex-col gap-1.5">
      {label ? (
        <label htmlFor={id} className="text-xs font-medium text-muted">
          {label}
        </label>
      ) : null}
      <textarea
        ref={ref}
        id={id}
        className={cn(
          "w-full rounded-xl border border-subtle bg-canvas px-3 py-2.5 text-sm text-ink placeholder:text-faint transition-colors focus:border-strong focus:outline-none disabled:opacity-50",
          error && "border-negative-border focus:border-negative",
          className,
        )}
        {...props}
      />
      {error ? <span className="text-xs text-negative">{error}</span> : null}
    </div>
  );
}
