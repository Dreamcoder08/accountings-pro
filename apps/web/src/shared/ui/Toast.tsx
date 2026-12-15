import { cva } from "class-variance-authority";
import { cn } from "@/shared/lib/cn";
import {
  AlertCircleIcon,
  CheckIcon,
  SparklesIcon,
  XIcon,
} from "@/shared/ui/Icons";

export const TOAST_TONE = {
  SUCCESS: "success",
  ERROR: "error",
  INFO: "info",
} as const;

export type ToastTone = (typeof TOAST_TONE)[keyof typeof TOAST_TONE];

export const toastVariants = cva(
  "pointer-events-auto flex items-start gap-3 rounded-2xl border bg-popover/95 p-3.5 text-popover-foreground shadow-xl backdrop-blur-md transition-all",
  {
    variants: {
      tone: {
        [TOAST_TONE.SUCCESS]: "border-positive-border",
        [TOAST_TONE.ERROR]: "border-negative-border",
        [TOAST_TONE.INFO]: "border-info-border",
      },
    },
    defaultVariants: {
      tone: TOAST_TONE.INFO,
    },
  },
);

export interface ToastMessage {
  id: string;
  title: string;
  description?: string;
  tone: ToastTone;
}

export interface ToastViewportProps {
  toasts: readonly ToastMessage[];
  onDismiss: (id: string) => void;
}

const TONE_ICON_COLOR: Record<ToastTone, string> = {
  [TOAST_TONE.SUCCESS]: "text-positive",
  [TOAST_TONE.ERROR]: "text-negative",
  [TOAST_TONE.INFO]: "text-info",
};

export function ToastViewport({
  toasts,
  onDismiss,
}: Readonly<ToastViewportProps>) {
  if (toasts.length === 0) {
    return null;
  }

  return (
    <div
      data-slot="toast-viewport"
      aria-live="polite"
      className="pointer-events-none fixed right-4 bottom-4 z-50 flex w-full max-w-sm flex-col gap-2"
    >
      {toasts.map((toast) => (
        <div
          key={toast.id}
          data-slot="toast"
          data-tone={toast.tone}
          className={toastVariants({ tone: toast.tone })}
        >
          <div className={cn("mt-0.5 shrink-0", TONE_ICON_COLOR[toast.tone])}>
            {toast.tone === TOAST_TONE.SUCCESS ? (
              <CheckIcon size={16} />
            ) : toast.tone === TOAST_TONE.ERROR ? (
              <AlertCircleIcon size={16} />
            ) : (
              <SparklesIcon size={16} />
            )}
          </div>
          <div className="min-w-0 flex-1">
            <p className="text-sm font-medium text-foreground">{toast.title}</p>
            {toast.description ? (
              <p className="mt-0.5 text-xs text-muted-foreground">
                {toast.description}
              </p>
            ) : null}
          </div>
          <button
            type="button"
            onClick={() => onDismiss(toast.id)}
            aria-label="Dismiss notification"
            className="cursor-pointer rounded-md p-1 text-faint transition-colors hover:bg-subtle-fill hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
          >
            <XIcon size={14} />
          </button>
        </div>
      ))}
    </div>
  );
}
