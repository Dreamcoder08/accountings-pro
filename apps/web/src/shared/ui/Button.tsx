import { cva, type VariantProps } from "class-variance-authority";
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

export const buttonVariants = cva(
  "inline-flex shrink-0 cursor-pointer items-center justify-center font-medium whitespace-nowrap transition-all duration-150 select-none focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:border-ring active:translate-y-[0.5px] disabled:pointer-events-none disabled:opacity-45",
  {
    variants: {
      variant: {
        [BUTTON_VARIANT.PRIMARY]:
          "border border-transparent bg-primary text-primary-foreground shadow-xs hover:bg-primary/90",
        [BUTTON_VARIANT.SECONDARY]:
          "border border-subtle bg-elevated text-foreground shadow-2xs hover:border-strong hover:bg-hover",
        [BUTTON_VARIANT.GHOST]:
          "border border-transparent bg-transparent text-muted-foreground hover:bg-subtle-fill hover:text-foreground",
        [BUTTON_VARIANT.DANGER]:
          "border border-negative-border bg-negative-soft text-negative hover:bg-negative/20",
        [BUTTON_VARIANT.AI]:
          "border border-transparent bg-linear-to-r from-ai-from via-ai-via to-ai-to text-primary-foreground shadow-sm hover:opacity-92",
      },
      size: {
        [BUTTON_SIZE.SM]: "h-8 gap-1.5 rounded-lg px-3 text-xs",
        [BUTTON_SIZE.MD]: "h-9 gap-2 rounded-xl px-3.5 text-sm",
        [BUTTON_SIZE.LG]: "h-11 gap-2 rounded-xl px-5 text-sm",
      },
    },
    defaultVariants: {
      variant: BUTTON_VARIANT.PRIMARY,
      size: BUTTON_SIZE.MD,
    },
  },
);

export interface ButtonProps
  extends ButtonHTMLAttributes<HTMLButtonElement>,
    VariantProps<typeof buttonVariants> {
  variant?: ButtonVariant;
  size?: ButtonSize;
  ref?: Ref<HTMLButtonElement>;
}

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
      data-slot="button"
      data-variant={variant}
      data-size={size}
      className={cn(buttonVariants({ variant, size }), className)}
      {...props}
    />
  );
}
