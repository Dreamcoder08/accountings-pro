import type { ButtonHTMLAttributes, Ref } from "react";
import { cn } from "@/shared/lib/cn";

export const BUTTON_VARIANT = {
  PRIMARY: "primary",
  SECONDARY: "secondary",
  GHOST: "ghost",
  DANGER: "danger",
  AI: "ai",
} as const;

export type ButtonVariant =
  (typeof BUTTON_VARIANT)[keyof typeof BUTTON_VARIANT];

export const BUTTON_SIZE = {
  SM: "sm",
  MD: "md",
  LG: "lg",
} as const;

export type ButtonSize = (typeof BUTTON_SIZE)[keyof typeof BUTTON_SIZE];

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant;
  size?: ButtonSize;
  ref?: Ref<HTMLButtonElement>;
}

const VARIANT_CLASSES: Record<ButtonVariant, string> = {
  [BUTTON_VARIANT.PRIMARY]:
    "bg-accent text-inverse hover:bg-accent-hover border border-transparent shadow-xs",
  [BUTTON_VARIANT.SECONDARY]:
    "bg-elevated text-ink hover:bg-hover border border-subtle",
  [BUTTON_VARIANT.GHOST]:
    "bg-transparent text-muted hover:text-ink hover:bg-subtle-fill border border-transparent",
  [BUTTON_VARIANT.DANGER]:
    "bg-negative-soft text-negative hover:opacity-90 border border-negative-border",
  [BUTTON_VARIANT.AI]:
    "bg-linear-to-r from-ai-from via-ai-via to-ai-to text-white hover:opacity-95 border border-transparent shadow-sm",
};

const SIZE_CLASSES: Record<ButtonSize, string> = {
  [BUTTON_SIZE.SM]: "h-8 px-3 text-xs rounded-lg gap-1.5",
  [BUTTON_SIZE.MD]: "h-9 px-3.5 text-sm rounded-xl gap-2",
  [BUTTON_SIZE.LG]: "h-11 px-5 text-sm rounded-xl gap-2",
};

export function Button({
  className,
  variant = BUTTON_VARIANT.PRIMARY,
  size = BUTTON_SIZE.MD,
  type = "button",
  ref,
  ...props
}: Readonly<ButtonProps>) {
  return (
    <button
      ref={ref}
      type={type}
      className={cn(
        "inline-flex cursor-pointer items-center justify-center font-medium transition-all duration-150 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent disabled:pointer-events-none disabled:opacity-45",
        VARIANT_CLASSES[variant],
        SIZE_CLASSES[size],
        className,
      )}
      {...props}
    />
  );
}
