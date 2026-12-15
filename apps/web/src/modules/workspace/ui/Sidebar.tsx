import { Link, useRouterState } from "@tanstack/react-router";
import type { JournalEntry } from "@/modules/ledger/model/ledger";
import {
  API_STATUS,
  THEME_MODES,
  WORKSPACE_ROUTES,
  type ApiStatus,
  type ThemeMode,
  type WorkspaceRoute,
} from "@/modules/workspace/model/workspace";
import { cn } from "@/shared/lib/cn";
import { formatCents } from "@/shared/lib/format";
import {
  BookOpenIcon,
  CommandIcon,
  HomeIcon,
  LayoutGridIcon,
  MoonIcon,
  ScaleIcon,
  ShieldAlertIcon,
  SidebarIcon,
  SparklesIcon,
  SunIcon,
  XIcon,
} from "@/shared/ui/Icons";

export interface SidebarProps {
  collapsed: boolean;
  mobileOpen: boolean;
  theme: ThemeMode;
  apiStatus: ApiStatus;
  storageMode: string;
  copilotEngine: string;
  engineName: string;
  openExceptionsCount: number;
  recentEntries: readonly JournalEntry[];
  onNavigate: (route: WorkspaceRoute) => void;
  onToggleCollapse: () => void;
  onCloseMobile: () => void;
  onOpenCommandPalette: () => void;
  onToggleTheme: () => void;
}

const NAV_ICON_KINDS = {
  BRIEFING: "briefing",
  SPARKLES: "sparkles",
  LEDGER: "ledger",
  BALANCE: "balance",
  EXCEPTIONS: "exceptions",
  TEMPLATES: "templates",
} as const;

type NavIconKind = (typeof NAV_ICON_KINDS)[keyof typeof NAV_ICON_KINDS];

interface NavItem {
  to: WorkspaceRoute;
  label: string;
  icon: NavIconKind;
}

const NAV_ITEMS: readonly NavItem[] = [
  {
    to: WORKSPACE_ROUTES.BRIEFING,
    label: "Executive Briefing",
    icon: NAV_ICON_KINDS.BRIEFING,
  },
  {
    to: WORKSPACE_ROUTES.COPILOT,
    label: "AI Copilot",
    icon: NAV_ICON_KINDS.SPARKLES,
  },
  {
    to: WORKSPACE_ROUTES.LEDGER,
    label: "Double-Entry Ledger",
    icon: NAV_ICON_KINDS.LEDGER,
  },
  {
    to: WORKSPACE_ROUTES.TRIAL_BALANCE,
    label: "Trial Balance",
    icon: NAV_ICON_KINDS.BALANCE,
  },
  {
    to: WORKSPACE_ROUTES.EXCEPTIONS,
    label: "Exception Queue",
    icon: NAV_ICON_KINDS.EXCEPTIONS,
  },
  {
    to: WORKSPACE_ROUTES.TEMPLATES,
    label: "Templates",
    icon: NAV_ICON_KINDS.TEMPLATES,
  },
];

function NavIcon({ kind }: Readonly<{ kind: NavIconKind }>) {
  switch (kind) {
    case NAV_ICON_KINDS.BRIEFING:
      return <HomeIcon size={16} />;
    case NAV_ICON_KINDS.SPARKLES:
      return <SparklesIcon size={16} />;
    case NAV_ICON_KINDS.LEDGER:
      return <BookOpenIcon size={16} />;
    case NAV_ICON_KINDS.BALANCE:
      return <ScaleIcon size={16} />;
    case NAV_ICON_KINDS.EXCEPTIONS:
      return <ShieldAlertIcon size={16} />;
    case NAV_ICON_KINDS.TEMPLATES:
      return <LayoutGridIcon size={16} />;
  }
}

export function Sidebar({
  collapsed,
  mobileOpen,
  theme,
  apiStatus,
  storageMode,
  copilotEngine,
  engineName,
  openExceptionsCount,
  recentEntries,
  onNavigate,
  onToggleCollapse,
  onCloseMobile,
  onOpenCommandPalette,
  onToggleTheme,
}: Readonly<SidebarProps>) {
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  });

  const statusColor =
    apiStatus === API_STATUS.ONLINE
      ? "bg-positive"
      : apiStatus === API_STATUS.OFFLINE
        ? "bg-negative"
        : "bg-warning";

  const statusLabel =
    apiStatus === API_STATUS.ONLINE
      ? `API Online · ${storageMode}`
      : apiStatus === API_STATUS.OFFLINE
        ? "Go API Offline"
        : "Checking API";

  const content = (
    <div className="flex h-full flex-col justify-between bg-card">
      <div className="flex flex-col gap-4 p-3.5">
        <div className="flex items-center justify-between gap-2 px-1 pt-1">
          {!collapsed ? (
            <div className="flex min-w-0 items-center gap-2.5">
              <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-xl bg-linear-to-br from-ai-from via-ai-via to-ai-to text-primary-foreground shadow-xs">
                <SparklesIcon size={15} />
              </div>
              <div className="min-w-0">
                <div className="flex items-center gap-1.5">
                  <span className="truncate text-sm font-semibold tracking-tight text-foreground">
                    Accountings Pro
                  </span>
                  <span className="rounded-md border border-subtle bg-background px-1.5 py-0.5 font-mono text-[11px] text-muted-foreground">
                    2026
                  </span>
                </div>
                <div className="mt-1 inline-flex items-center gap-1.5 rounded-full border border-subtle bg-background/80 px-2 py-0.5 text-[11px] text-muted-foreground">
                  <span
                    className={cn("h-1.5 w-1.5 rounded-full", statusColor)}
                  />
                  <span className="truncate">{statusLabel}</span>
                </div>
              </div>
            </div>
          ) : (
            <div className="mx-auto flex h-8 w-8 items-center justify-center rounded-xl bg-linear-to-br from-ai-from via-ai-via to-ai-to text-primary-foreground shadow-xs">
              <SparklesIcon size={15} />
            </div>
          )}

          <button
            type="button"
            onClick={onToggleCollapse}
            aria-label={collapsed ? "Expand sidebar" : "Collapse sidebar"}
            className="hidden h-7 w-7 cursor-pointer items-center justify-center rounded-lg text-faint transition-colors hover:bg-subtle-fill hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50 lg:inline-flex"
          >
            <SidebarIcon size={15} />
          </button>

          <button
            type="button"
            onClick={onCloseMobile}
            aria-label="Close navigation menu"
            className="inline-flex h-7 w-7 cursor-pointer items-center justify-center rounded-lg text-faint transition-colors hover:bg-subtle-fill hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50 lg:hidden"
          >
            <XIcon size={15} />
          </button>
        </div>

        <button
          type="button"
          onClick={onOpenCommandPalette}
          className={cn(
            "flex cursor-pointer items-center rounded-xl border border-subtle bg-background px-2.5 py-2 text-xs text-muted-foreground transition-colors hover:border-strong hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50",
            collapsed ? "justify-center" : "justify-between gap-2",
          )}
          title="Open Command Palette (⌘K)"
        >
          <span className="flex items-center gap-2">
            <CommandIcon size={14} />
            {!collapsed ? <span>Quick search...</span> : null}
          </span>
          {!collapsed ? (
            <kbd className="rounded-md border border-subtle bg-card px-1.5 py-0.5 font-mono text-[11px] text-faint">
              ⌘K
            </kbd>
          ) : null}
        </button>

        <nav aria-label="Primary navigation" className="flex flex-col gap-1">
          {NAV_ITEMS.map((item) => {
            const isActive = pathname === item.to;
            const showExceptionsBadge =
              item.to === WORKSPACE_ROUTES.EXCEPTIONS &&
              openExceptionsCount > 0;

            return (
              <Link
                key={item.to}
                to={item.to}
                onClick={onCloseMobile}
                title={collapsed ? item.label : undefined}
                className={cn(
                  "relative flex items-center justify-between gap-2 rounded-xl px-2.5 py-2 text-xs font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50",
                  collapsed && "justify-center",
                  isActive
                    ? "bg-elevated text-foreground shadow-2xs"
                    : "text-muted-foreground hover:bg-subtle-fill hover:text-foreground",
                  isActive &&
                    !collapsed &&
                    "before:absolute before:top-2 before:bottom-2 before:left-0 before:w-0.5 before:rounded-full before:bg-accent",
                )}
              >
                <span className="flex min-w-0 items-center gap-2.5">
                  <span className={cn(isActive ? "text-accent" : "text-faint")}>
                    <NavIcon kind={item.icon} />
                  </span>
                  {!collapsed ? (
                    <span className="truncate">{item.label}</span>
                  ) : null}
                </span>

                {!collapsed && showExceptionsBadge ? (
                  <span className="rounded-full border border-warning-border bg-warning-soft px-1.5 py-0.5 font-mono text-[11px] font-semibold tabular-nums text-warning">
                    {openExceptionsCount}
                  </span>
                ) : null}
              </Link>
            );
          })}
        </nav>

        {!collapsed && recentEntries.length > 0 ? (
          <div className="mt-1 border-t border-subtle pt-4">
            <p className="px-2 text-[11px] font-medium uppercase tracking-wider text-faint">
              Recent Postings
            </p>
            <div className="mt-2 flex flex-col gap-1">
              {recentEntries.slice(0, 4).map((entry) => (
                <button
                  key={entry.id}
                  type="button"
                  onClick={() => {
                    onNavigate(WORKSPACE_ROUTES.LEDGER);
                    onCloseMobile();
                  }}
                  className="flex cursor-pointer items-center justify-between gap-2 rounded-lg px-2 py-1.5 text-left text-xs transition-colors hover:bg-subtle-fill focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
                >
                  <span className="truncate font-mono text-muted-foreground">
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

      <div className="border-t border-subtle p-3.5">
        <div
          className={cn(
            "flex items-center gap-2",
            collapsed ? "flex-col" : "justify-between",
          )}
        >
          {!collapsed ? (
            <div className="min-w-0">
              <p className="truncate font-mono text-[11px] text-muted-foreground">
                {engineName}
              </p>
              <p className="truncate font-mono text-[11px] text-faint">
                copilot: {copilotEngine}
              </p>
            </div>
          ) : null}

          <button
            type="button"
            onClick={onToggleTheme}
            aria-label={`Switch to ${theme === THEME_MODES.DARK ? "light" : "dark"} mode`}
            title={`Switch to ${theme === THEME_MODES.DARK ? "light" : "dark"} mode`}
            className="inline-flex h-8 w-8 shrink-0 cursor-pointer items-center justify-center rounded-xl border border-subtle bg-background text-muted-foreground transition-colors hover:border-strong hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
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
