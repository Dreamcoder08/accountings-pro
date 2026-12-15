import { useEffect, useRef, type ReactNode } from "react";
import { cn } from "@/shared/lib/cn";
import { XIcon } from "@/shared/ui/Icons";

export interface ModalProps {
  open: boolean;
  onClose: () => void;
  title?: string;
  description?: string;
  maxWidthClass?: string;
  children: ReactNode;
}

const FOCUSABLE_SELECTOR = [
  "a[href]",
  "button:not([disabled])",
  "input:not([disabled]):not([type='hidden'])",
  "select:not([disabled])",
  "textarea:not([disabled])",
  "[tabindex]:not([tabindex='-1'])",
].join(",");

export function Modal({
  open,
  onClose,
  title,
  description,
  maxWidthClass = "max-w-lg",
  children,
}: Readonly<ModalProps>) {
  const contentRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) {
      return;
    }

    const previousFocus =
      document.activeElement instanceof HTMLElement ? document.activeElement : null;

    function focusFirst() {
      const content = contentRef.current;
      if (!content) {
        return;
      }
      const preferred = content.querySelector<HTMLElement>(
        "input:not([type='hidden']), select, textarea, [data-autofocus]",
      );
      const focusable = [preferred, ...content.querySelectorAll<HTMLElement>(FOCUSABLE_SELECTOR)]
        .filter((element): element is HTMLElement => element !== null);
      focusable[0]?.focus();
    }

    const rafId = requestAnimationFrame(focusFirst);

    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") {
        onClose();
        return;
      }
      if (event.key !== "Tab" || !contentRef.current) {
        return;
      }
      const focusables = Array.from(
        contentRef.current.querySelectorAll<HTMLElement>(FOCUSABLE_SELECTOR),
      ).filter((element) => element.offsetParent !== null || element === document.activeElement);
      const first = focusables[0];
      const last = focusables.at(-1);
      if (!first || !last) {
        event.preventDefault();
        return;
      }
      const active = document.activeElement;
      if (event.shiftKey && (active === first || !contentRef.current.contains(active))) {
        event.preventDefault();
        last.focus();
      } else if (!event.shiftKey && active === last) {
        event.preventDefault();
        first.focus();
      }
    }

    window.addEventListener("keydown", handleKeyDown);
    return () => {
      cancelAnimationFrame(rafId);
      window.removeEventListener("keydown", handleKeyDown);
      previousFocus?.focus();
    };
  }, [open, onClose]);

  if (!open) {
    return null;
  }

  return (
    <div
      data-slot="dialog"
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/65 p-4 backdrop-blur-sm"
      role="dialog"
      aria-modal="true"
      aria-label={title ?? "Dialog"}
      onClick={onClose}
    >
      <div
        ref={contentRef}
        data-slot="dialog-content"
        className={cn(
          "w-full overflow-hidden rounded-2xl border border-strong bg-popover text-popover-foreground shadow-2xl",
          maxWidthClass,
        )}
        onClick={(event) => event.stopPropagation()}
      >
        {title ? (
          <div
            data-slot="dialog-header"
            className="flex items-start justify-between gap-4 border-b border-subtle px-5 py-4"
          >
            <div>
              <h2
                data-slot="dialog-title"
                className="text-base font-semibold tracking-tight text-foreground"
              >
                {title}
              </h2>
              {description ? (
                <p
                  data-slot="dialog-description"
                  className="mt-0.5 text-xs text-muted-foreground"
                >
                  {description}
                </p>
              ) : null}
            </div>
            <button
              type="button"
              onClick={onClose}
              aria-label="Close dialog"
              className="flex h-7 w-7 cursor-pointer items-center justify-center rounded-lg text-muted-foreground transition-colors hover:bg-subtle-fill hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
            >
              <XIcon size={15} />
            </button>
          </div>
        ) : null}
        <div className="p-5">{children}</div>
      </div>
    </div>
  );
}
