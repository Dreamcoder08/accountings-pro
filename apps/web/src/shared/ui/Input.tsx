import { cva } from "class-variance-authority";
import type { InputHTMLAttributes, Ref, TextareaHTMLAttributes } from "react";
import { cn } from "@/shared/lib/cn";

export const inputVariants = cva(
  "w-full rounded-xl border border-input bg-background text-sm text-foreground placeholder:text-faint transition-all duration-150 focus-visible:border-ring focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50",
  {
    variants: {
      control: {
        input: "h-9 px-3",
        textarea: "px-3 py-2.5",
      },
      invalid: {
        false: "",
        true: "border-negative-border focus-visible:border-negative focus-visible:ring-negative/30",
      },
    },
    defaultVariants: {
      control: "input",
      invalid: false,
    },
  },
);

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
    <div data-slot="field" className="flex flex-col gap-1.5">
      {label ? (
        <label
          htmlFor={id}
          data-slot="label"
          className="text-xs font-medium text-muted-foreground"
        >
          {label}
        </label>
      ) : null}
      <input
        ref={ref}
        id={id}
        data-slot="input"
        aria-invalid={error ? true : undefined}
        className={cn(
          inputVariants({ control: "input", invalid: Boolean(error) }),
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
    <div data-slot="field" className="flex flex-col gap-1.5">
      {label ? (
        <label
          htmlFor={id}
          data-slot="label"
          className="text-xs font-medium text-muted-foreground"
        >
          {label}
        </label>
      ) : null}
      <textarea
        ref={ref}
        id={id}
        data-slot="textarea"
        aria-invalid={error ? true : undefined}
        className={cn(
          inputVariants({ control: "textarea", invalid: Boolean(error) }),
          className,
        )}
        {...props}
      />
      {error ? <span className="text-xs text-negative">{error}</span> : null}
    </div>
  );
}
