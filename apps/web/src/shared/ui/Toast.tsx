import { cn } from "@/shared/lib/cn";
import { AlertCircleIcon, CheckIcon, SparklesIcon, XIcon } from "@/shared/ui/Icons";

export const TOAST_TONE = {
  SUCCESS: "success",
  ERROR: "error",
  INFO: "info",
} as const;

export type ToastTone = (typeof TOAST_TONE)[keyof typeof TOAST_TONE];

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

const TONE_BORDER: Record<ToastTone, string> = {
  [TOAST_TONE.SUCCESS]: "border-positive-border",
  [TOAST_TONE.ERROR]: "border-negative-border",
  [TOAST_TONE.INFO]: "border-info-border",
};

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
      aria-live="polite"
      className="pointer-events-none fixed right-4 bottom-4 z-50 flex w-full max-w-sm flex-col gap-2"
    >
      {toasts.map((toast) => (
        <div
          key={toast.id}
          className={cn(
            "pointer-events-auto flex items-start gap-3 rounded-2xl border bg-surface/95 p-3.5 shadow-xl backdrop-blur-md",
            TONE_BORDER[toast.tone],
          )}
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
            <p className="text-sm font-medium text-ink">{toast.title}</p>
            {toast.description ? (
              <p className="mt-0.5 text-xs text-muted">{toast.description}</p>
            ) : null}
          </div>
          <button
            type="button"
            onClick={() => onDismiss(toast.id)}
            aria-label="Dismiss notification"
            className="cursor-pointer rounded-md p-1 text-faint transition-colors hover:bg-subtle-fill hover:text-ink"
          >
            <XIcon size={14} />
          </button>
        </div>
      ))}
    </div>
  );
}
