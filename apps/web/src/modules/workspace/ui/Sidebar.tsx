import type { JournalEntry } from "@/modules/ledger/model/ledger";
import {
  API_STATUS,
  THEME_MODES,
  WORKSPACE_VIEWS,
  type ApiStatus,
  type ThemeMode,
  type WorkspaceView,
} from "@/modules/workspace/model/workspace";
import { cn } from "@/shared/lib/cn";
import { formatCents } from "@/shared/lib/format";
import {
  BookOpenIcon,
  CommandIcon,
  LayoutGridIcon,
  MoonIcon,
  ScaleIcon,
  SidebarIcon,
  SparklesIcon,
  SunIcon,
  XIcon,
} from "@/shared/ui/Icons";

export interface SidebarProps {
  activeView: WorkspaceView;
  collapsed: boolean;
  mobileOpen: boolean;
  theme: ThemeMode;
  apiStatus: ApiStatus;
  engineName: string;
  recentEntries: readonly JournalEntry[];
  onSelectView: (view: WorkspaceView) => void;
  onToggleCollapse: () => void;
  onCloseMobile: () => void;
  onOpenCommandPalette: () => void;
  onToggleTheme: () => void;
}

const NAV_ICON_KINDS = {
  SPARKLES: "sparkles",
  LEDGER: "ledger",
  BALANCE: "balance",
  TEMPLATES: "templates",
} as const;

type NavIconKind = (typeof NAV_ICON_KINDS)[keyof typeof NAV_ICON_KINDS];

interface NavItem {
  id: WorkspaceView;
  label: string;
  icon: NavIconKind;
}

const NAV_ITEMS: readonly NavItem[] = [
  { id: WORKSPACE_VIEWS.COPILOT, label: "AI Copilot", icon: NAV_ICON_KINDS.SPARKLES },
  {
    id: WORKSPACE_VIEWS.LEDGER,
    label: "Double-Entry Ledger",
    icon: NAV_ICON_KINDS.LEDGER,
  },
  {
    id: WORKSPACE_VIEWS.TRIAL_BALANCE,
    label: "Trial Balance",
    icon: NAV_ICON_KINDS.BALANCE,
  },
  { id: WORKSPACE_VIEWS.TEMPLATES, label: "Templates", icon: NAV_ICON_KINDS.TEMPLATES },
];

function NavIcon({ kind }: Readonly<{ kind: NavIconKind }>) {
  switch (kind) {
    case NAV_ICON_KINDS.SPARKLES:
      return <SparklesIcon size={16} />;
    case NAV_ICON_KINDS.LEDGER:
      return <BookOpenIcon size={16} />;
    case NAV_ICON_KINDS.BALANCE:
      return <ScaleIcon size={16} />;
    case NAV_ICON_KINDS.TEMPLATES:
      return <LayoutGridIcon size={16} />;
  }
}

export function Sidebar({
  activeView,
  collapsed,
  mobileOpen,
  theme,
  apiStatus,
  engineName,
  recentEntries,
  onSelectView,
  onToggleCollapse,
  onCloseMobile,
  onOpenCommandPalette,
  onToggleTheme,
}: Readonly<SidebarProps>) {
  const statusColor =
    apiStatus === API_STATUS.ONLINE
      ? "bg-positive"
      : apiStatus === API_STATUS.OFFLINE
        ? "bg-negative"
        : "bg-warning";

  const statusLabel =
    apiStatus === API_STATUS.ONLINE
      ? "Go API Online"
      : apiStatus === API_STATUS.OFFLINE
        ? "Go API Offline"
        : "Checking API";

  const content = (
    <div className="flex h-full flex-col justify-between bg-surface">
      <div className="flex flex-col gap-4 p-3">
        <div className="flex items-center justify-between gap-2 px-1.5 pt-1">
          {!collapsed ? (
            <div className="flex min-w-0 items-center gap-2.5">
              <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-xl bg-linear-to-br from-ai-from via-ai-via to-ai-to text-white shadow-xs">
                <SparklesIcon size={15} />
              </div>
              <div className="min-w-0">
                <div className="flex items-center gap-1.5">
                  <span className="truncate text-sm font-semibold tracking-tight text-ink">
                    Accountings Pro
                  </span>
                  <span className="rounded-md border border-subtle bg-canvas px-1.5 py-0.5 font-mono text-[10px] text-muted">
                    2026
                  </span>
                </div>
                <div className="mt-0.5 flex items-center gap-1.5 text-[11px] text-faint">
                  <span className={cn("h-1.5 w-1.5 rounded-full", statusColor)} />
                  <span className="truncate">{statusLabel}</span>
                </div>
              </div>
            </div>
          ) : (
            <div className="mx-auto flex h-8 w-8 items-center justify-center rounded-xl bg-linear-to-br from-ai-from via-ai-via to-ai-to text-white">
              <SparklesIcon size={15} />
            </div>
          )}

          <button
            type="button"
            onClick={onToggleCollapse}
            aria-label={collapsed ? "Expand sidebar" : "Collapse sidebar"}
            className="hidden h-7 w-7 cursor-pointer items-center justify-center rounded-lg text-faint transition-colors hover:bg-subtle-fill hover:text-ink lg:inline-flex"
          >
            <SidebarIcon size={15} />
          </button>

          <button
            type="button"
            onClick={onCloseMobile}
            aria-label="Close navigation menu"
            className="inline-flex h-7 w-7 cursor-pointer items-center justify-center rounded-lg text-faint transition-colors hover:bg-subtle-fill hover:text-ink lg:hidden"
          >
            <XIcon size={15} />
          </button>
        </div>

        <button
          type="button"
          onClick={onOpenCommandPalette}
          className={cn(
            "flex cursor-pointer items-center rounded-xl border border-subtle bg-canvas px-2.5 py-2 text-xs text-muted transition-colors hover:border-strong hover:text-ink",
            collapsed ? "justify-center" : "justify-between gap-2",
          )}
          title="Open Command Palette (⌘K)"
        >
          <span className="flex items-center gap-2">
            <CommandIcon size={14} />
            {!collapsed ? <span>Quick search...</span> : null}
          </span>
          {!collapsed ? (
            <kbd className="rounded-md border border-subtle bg-surface px-1.5 py-0.5 font-mono text-[10px] text-faint">
              ⌘K
            </kbd>
          ) : null}
        </button>

        <nav aria-label="Primary navigation" className="flex flex-col gap-1">
          {NAV_ITEMS.map((item) => {
            const isActive = activeView === item.id;
            return (
              <button
                key={item.id}
                type="button"
                onClick={() => {
                  onSelectView(item.id);
                  onCloseMobile();
                }}
                title={collapsed ? item.label : undefined}
                className={cn(
                  "flex cursor-pointer items-center gap-2.5 rounded-xl px-2.5 py-2 text-xs font-medium transition-colors",
                  collapsed && "justify-center",
                  isActive
                    ? "bg-elevated text-ink shadow-2xs"
                    : "text-muted hover:bg-subtle-fill hover:text-ink",
                )}
              >
                <span className={cn(isActive ? "text-accent" : "text-faint")}>
                  <NavIcon kind={item.icon} />
                </span>
                {!collapsed ? <span className="truncate">{item.label}</span> : null}
              </button>
            );
          })}
        </nav>

        {!collapsed && recentEntries.length > 0 ? (
          <div className="mt-2 border-t border-subtle pt-4">
            <p className="px-2 text-[11px] font-medium uppercase tracking-wider text-faint">
              Recent Postings
            </p>
            <div className="mt-2 flex flex-col gap-1">
              {recentEntries.slice(0, 4).map((entry) => (
                <button
                  key={entry.id}
                  type="button"
                  onClick={() => {
                    onSelectView(WORKSPACE_VIEWS.LEDGER);
                    onCloseMobile();
                  }}
                  className="flex cursor-pointer items-center justify-between gap-2 rounded-lg px-2 py-1.5 text-left text-xs transition-colors hover:bg-subtle-fill"
                >
                  <span className="truncate font-mono text-muted">
                    {entry.reference}
                  </span>
                  <span className="shrink-0 font-mono text-[11px] tabular-nums text-faint">
                    {formatCents(entry.totalDebitCents, entry.currency)}
                  </span>
                </button>
              ))}
            </div>
          </div>
        ) : null}
      </div>

      <div className="border-t border-subtle p-3">
        <div
          className={cn(
            "flex items-center gap-2",
            collapsed ? "flex-col" : "justify-between",
          )}
        >
          {!collapsed ? (
            <div className="min-w-0">
              <p className="truncate font-mono text-[11px] text-muted">
                {engineName} · Rust-ready
              </p>
            </div>
          ) : null}

          <button
            type="button"
            onClick={onToggleTheme}
            aria-label={`Switch to ${theme === THEME_MODES.DARK ? "light" : "dark"} mode`}
            title={`Switch to ${theme === THEME_MODES.DARK ? "light" : "dark"} mode`}
            className="inline-flex h-8 w-8 shrink-0 cursor-pointer items-center justify-center rounded-xl border border-subtle bg-canvas text-muted transition-colors hover:border-strong hover:text-ink"
          >
            {theme === THEME_MODES.DARK ? (
              <SunIcon size={14} />
            ) : (
              <MoonIcon size={14} />
            )}
          </button>
        </div>
      </div>
    </div>
  );

  return (
    <>
      <aside
        className={cn(
          "hidden shrink-0 border-r border-subtle transition-[width] duration-200 lg:block",
          collapsed ? "w-[68px]" : "w-64",
        )}
      >
        <div className="sticky top-0 h-screen">{content}</div>
      </aside>

      {mobileOpen ? (
        <div
          className="fixed inset-0 z-40 flex bg-black/60 backdrop-blur-xs lg:hidden"
          onClick={onCloseMobile}
        >
          <aside
            className="h-full w-72 border-r border-subtle bg-surface shadow-2xl"
            onClick={(event) => event.stopPropagation()}
          >
            {content}
          </aside>
        </div>
      ) : null}
    </>
  );
}
