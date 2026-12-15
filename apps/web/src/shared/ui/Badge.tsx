import { cva, type VariantProps } from "class-variance-authority";
import type { HTMLAttributes } from "react";
import { cn } from "@/shared/lib/cn";

export const BADGE_TONE = {
  NEUTRAL: "neutral",
  SUCCESS: "success",
  WARNING: "warning",
  DANGER: "danger",
  INFO: "info",
  AI: "ai",
} as const;

export type BadgeTone = (typeof BADGE_TONE)[keyof typeof BADGE_TONE];

export const badgeVariants = cva(
  "inline-flex shrink-0 items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-xs font-medium tracking-tight whitespace-nowrap transition-colors",
  {
    variants: {
      tone: {
        [BADGE_TONE.NEUTRAL]:
          "border-subtle bg-subtle-fill text-muted-foreground",
        [BADGE_TONE.SUCCESS]:
          "border-positive-border bg-positive-soft text-positive",
        [BADGE_TONE.WARNING]:
          "border-warning-border bg-warning-soft text-warning",
        [BADGE_TONE.DANGER]:
          "border-negative-border bg-negative-soft text-negative",
        [BADGE_TONE.INFO]: "border-info-border bg-info-soft text-info",
        [BADGE_TONE.AI]:
          "border-strong bg-linear-to-r from-ai-from/15 via-ai-via/15 to-ai-to/15 text-foreground",
      },
    },
    defaultVariants: {
      tone: BADGE_TONE.NEUTRAL,
    },
  },
);

export interface BadgeProps
  extends HTMLAttributes<HTMLSpanElement>,
    VariantProps<typeof badgeVariants> {
  tone?: BadgeTone;
}

export function Badge({
  className,
  tone = BADGE_TONE.NEUTRAL,
  ...props
}: Readonly<BadgeProps>) {
  return (
    <span
      data-slot="badge"
      data-tone={tone}
      className={cn(badgeVariants({ tone }), className)}
      {...props}
    />
  );
}
