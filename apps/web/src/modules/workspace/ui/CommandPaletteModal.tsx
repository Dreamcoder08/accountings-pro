import { useEffect, useRef, useState } from "react";
import type { CommandPaletteItem } from "@/modules/workspace/model/workspace";
import { cn } from "@/shared/lib/cn";
import { ArrowRightIcon, SearchIcon } from "@/shared/ui/Icons";
import { Modal } from "@/shared/ui/Modal";

export interface CommandPaletteModalProps {
  open: boolean;
  items: readonly CommandPaletteItem[];
  onClose: () => void;
}

export function CommandPaletteModal({
  open,
  items,
  onClose,
}: Readonly<CommandPaletteModalProps>) {
  const [query, setQuery] = useState("");
  const [activeIndex, setActiveIndex] = useState(0);
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (!open) {
      return;
    }
    setQuery("");
    setActiveIndex(0);
    requestAnimationFrame(() => {
      inputRef.current?.focus();
    });
  }, [open]);

  const normalized = query.trim().toLowerCase();
  const filtered = items.filter((item) => {
    if (normalized.length === 0) {
      return true;
    }
    return (
      item.label.toLowerCase().includes(normalized) ||
      item.description.toLowerCase().includes(normalized) ||
      item.group.toLowerCase().includes(normalized) ||
      item.keywords.toLowerCase().includes(normalized)
    );
  });

  const safeActiveIndex =
    filtered.length === 0 ? 0 : Math.min(activeIndex, filtered.length - 1);

  function handleSelect(item: CommandPaletteItem) {
    onClose();
    item.onSelect();
  }

  return (
    <Modal open={open} onClose={onClose} maxWidthClass="max-w-xl">
      <div className="-m-5">
        <div className="flex items-center gap-2.5 border-b border-subtle px-4 py-3">
          <SearchIcon size={16} className="shrink-0 text-faint" />
          <input
            ref={inputRef}
            value={query}
            onChange={(event) => {
              setQuery(event.target.value);
              setActiveIndex(0);
            }}
            onKeyDown={(event) => {
              if (event.key === "ArrowDown") {
                event.preventDefault();
                setActiveIndex((prev) =>
                  filtered.length === 0 ? 0 : (prev + 1) % filtered.length,
                );
              } else if (event.key === "ArrowUp") {
                event.preventDefault();
                setActiveIndex((prev) =>
                  filtered.length === 0
                    ? 0
                    : (prev - 1 + filtered.length) % filtered.length,
                );
              } else if (event.key === "Enter") {
                event.preventDefault();
                const selected = filtered[safeActiveIndex];
                if (selected) {
                  handleSelect(selected);
                }
              }
            }}
            placeholder="Jump to view, run an action, or ask Copilot..."
            aria-label="Command palette search"
            className="w-full bg-transparent text-sm text-ink placeholder:text-faint focus:outline-none"
          />
          <kbd className="rounded-md border border-subtle bg-canvas px-1.5 py-0.5 font-mono text-[10px] text-faint">
            ESC
          </kbd>
        </div>

        <div className="max-h-80 overflow-y-auto p-2">
          {filtered.length === 0 ? (
            <p className="px-4 py-8 text-center text-xs text-muted-foreground">
              No commands matching &ldquo;{query}&rdquo;.
            </p>
          ) : (
            <div className="flex flex-col gap-0.5">
              {filtered.map((item, index) => {
                const isSelected = index === safeActiveIndex;
                return (
                  <button
                    key={item.id}
                    type="button"
                    onMouseEnter={() => setActiveIndex(index)}
                    onClick={() => handleSelect(item)}
                    className={cn(
                      "flex w-full cursor-pointer items-center justify-between gap-3 rounded-xl px-3 py-2.5 text-left transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50",
                      isSelected
                        ? "bg-elevated text-foreground"
                        : "text-muted-foreground hover:bg-subtle-fill",
                    )}
                  >
                    <div className="min-w-0">
                      <div className="flex items-center gap-2">
                        <span className="rounded-md border border-subtle bg-background px-1.5 py-0.5 text-[10px] font-medium uppercase text-faint">
                          {item.group}
                        </span>
                        <span className="truncate text-sm font-medium text-foreground">
                          {item.label}
                        </span>
                      </div>
                      <p className="mt-0.5 truncate text-xs text-faint">
                        {item.description}
                      </p>
                    </div>
                    <ArrowRightIcon
                      size={14}
                      className={cn(
                        "shrink-0 transition-opacity",
                        isSelected ? "opacity-100 text-accent" : "opacity-0",
                      )}
                    />
                  </button>
                );
              })}
            </div>
          )}
        </div>
      </div>
    </Modal>
  );
}
