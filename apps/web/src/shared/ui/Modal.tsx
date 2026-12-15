import { useEffect, type ReactNode } from "react";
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

export function Modal({
  open,
  onClose,
  title,
  description,
  maxWidthClass = "max-w-lg",
  children,
}: Readonly<ModalProps>) {
  useEffect(() => {
    if (!open) {
      return;
    }

    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") {
        onClose();
      }
    }

    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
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
      onClick={onClose}
    >
      <div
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
