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

export interface BadgeProps extends HTMLAttributes<HTMLSpanElement> {
  tone?: BadgeTone;
}

const TONE_CLASSES: Record<BadgeTone, string> = {
  [BADGE_TONE.NEUTRAL]: "bg-subtle-fill text-muted border-subtle",
  [BADGE_TONE.SUCCESS]: "bg-positive-soft text-positive border-positive-border",
  [BADGE_TONE.WARNING]: "bg-warning-soft text-warning border-warning-border",
  [BADGE_TONE.DANGER]: "bg-negative-soft text-negative border-negative-border",
  [BADGE_TONE.INFO]: "bg-info-soft text-info border-info-border",
  [BADGE_TONE.AI]:
    "bg-linear-to-r from-ai-from/15 via-ai-via/15 to-ai-to/15 text-ink border-strong",
};

export function Badge({
  className,
  tone = BADGE_TONE.NEUTRAL,
  ...props
}: Readonly<BadgeProps>) {
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-xs font-medium tracking-tight",
        TONE_CLASSES[tone],
        className,
      )}
      {...props}
    />
  );
}
