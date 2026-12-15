import { useEffect, useState, type ReactNode } from "react";
import {
  THEME_MODES,
  WORKSPACE_ROUTES,
  type CommandPaletteItem,
} from "@/modules/workspace/model/workspace";
import { useWorkspace } from "@/modules/workspace/model/workspace-context";
import { CommandPaletteModal } from "@/modules/workspace/ui/CommandPaletteModal";
import { Sidebar } from "@/modules/workspace/ui/Sidebar";
import { CommandIcon, SidebarIcon, SparklesIcon } from "@/shared/ui/Icons";
import { ToastViewport } from "@/shared/ui/Toast";

export interface WorkspaceShellContainerProps {
  children: ReactNode;
}

export function WorkspaceShellContainer({
  children,
}: Readonly<WorkspaceShellContainerProps>) {
  const {
    theme,
    apiStatus,
    storageMode,
    copilotEngine,
    entries,
    summary,
    openExceptionsCount,
    toasts,
    toggleTheme,
    dismissToast,
    triggerCreateTemplate,
    handleAskCopilot,
    navigateTo,
  } = useWorkspace();

  const [sidebarCollapsed, setSidebarCollapsed] = useState(false);
  const [mobileSidebarOpen, setMobileSidebarOpen] = useState(false);
  const [paletteOpen, setPaletteOpen] = useState(false);

  useEffect(() => {
    function handleKeyDown(event: KeyboardEvent) {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k") {
        event.preventDefault();
        setPaletteOpen((prev) => !prev);
      }
    }
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, []);

  const commandItems: CommandPaletteItem[] = [
    {
      id: "nav-briefing",
      group: "View",
      label: "Executive Briefing",
      description:
        "Predictive close readiness score, cash position, and prioritized actions",
      keywords: "home briefing overview close readiness score executive",
      onSelect: () => navigateTo(WORKSPACE_ROUTES.BRIEFING),
    },
    {
      id: "nav-copilot",
      group: "View",
      label: "AI Accounting Copilot",
      description:
        "Draft journal entries, ingest CSV/JSON/XML documents, and analyze balances",
      keywords: "ai chat assistant copilot prompt ingest document",
      onSelect: () => navigateTo(WORKSPACE_ROUTES.COPILOT),
    },
    {
      id: "nav-ledger",
      group: "View",
      label: "Double-Entry Ledger Studio",
      description:
        "Compose multi-line journal entries, manage periods, and post reversals",
      keywords: "journal entry debit credit post validate reverse period",
      onSelect: () => navigateTo(WORKSPACE_ROUTES.LEDGER),
    },
    {
      id: "nav-trial-balance",
      group: "View",
      label: "Trial Balance & Analytics",
      description:
        "Inspect real-time account balances and KPI integrity metrics",
      keywords: "trial balance kpi analytics accounts summary",
      onSelect: () => navigateTo(WORKSPACE_ROUTES.TRIAL_BALANCE),
    },
    {
      id: "nav-exceptions",
      group: "View",
      label: "Governed Exception Queue",
      description:
        "Review, approve, or dismiss flagged journal entries and anomalies",
      keywords: "exceptions queue governance approve dismiss anomaly confidence",
      onSelect: () => navigateTo(WORKSPACE_ROUTES.EXCEPTIONS),
    },
    {
      id: "nav-templates",
      group: "View",
      label: "Templates Library",
      description:
        "Manage standardized accounting templates across all categories",
      keywords: "templates balance cashflow tax payroll audit crud",
      onSelect: () => navigateTo(WORKSPACE_ROUTES.TEMPLATES),
    },
    {
      id: "action-new-entry",
      group: "Action",
      label: "New Journal Entry",
      description: "Jump to the multi-line Double-Entry Ledger composer",
      keywords: "create book record journal entry",
      onSelect: () => navigateTo(WORKSPACE_ROUTES.LEDGER),
    },
    {
      id: "action-new-template",
      group: "Action",
      label: "Create Template",
      description: "Open the Create Template modal in the Templates Library",
      keywords: "add new template publish",
      onSelect: triggerCreateTemplate,
    },
    {
      id: "action-analyze-balance",
      group: "Copilot",
      label: "Analyze Trial Balance",
      description:
        "Run an AI diagnostic on current posted accounts and totals",
      keywords: "copilot inspect trial balance summary",
      onSelect: () => handleAskCopilot("Analyze current trial balance"),
    },
    {
      id: "action-draft-payroll",
      group: "Copilot",
      label: "Draft Payroll Accrual Entry",
      description:
        "Ask Copilot to prepare a balanced $4,500 payroll accrual entry",
      keywords: "payroll accrual draft entry salary",
      onSelect: () =>
        handleAskCopilot("Draft a $4,500 payroll accrual entry"),
    },
    {
      id: "action-toggle-theme",
      group: "Preference",
      label: `Switch to ${theme === THEME_MODES.DARK ? "Light" : "Dark"} Mode`,
      description: "Toggle between Obsidian Dark and Daylight Alabaster themes",
      keywords: "theme dark light appearance color",
      onSelect: toggleTheme,
    },
  ];

  return (
    <div className="flex min-h-screen bg-background text-foreground">
      <Sidebar
        collapsed={sidebarCollapsed}
        mobileOpen={mobileSidebarOpen}
        theme={theme}
        apiStatus={apiStatus}
        storageMode={storageMode}
        copilotEngine={copilotEngine}
        engineName={summary?.engine ?? "go-native-v1"}
        openExceptionsCount={openExceptionsCount}
        recentEntries={entries}
        onNavigate={navigateTo}
        onToggleCollapse={() => setSidebarCollapsed((prev) => !prev)}
        onCloseMobile={() => setMobileSidebarOpen(false)}
        onOpenCommandPalette={() => setPaletteOpen(true)}
        onToggleTheme={toggleTheme}
      />

      <div className="flex min-w-0 flex-1 flex-col">
        <header className="sticky top-0 z-20 flex h-14 items-center justify-between border-b border-subtle bg-background/85 px-4 backdrop-blur-md lg:hidden">
          <div className="flex items-center gap-2.5">
            <button
              type="button"
              onClick={() => setMobileSidebarOpen(true)}
              aria-label="Open navigation menu"
              className="inline-flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg border border-subtle bg-card text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
            >
              <SidebarIcon size={16} />
            </button>
            <div className="flex items-center gap-1.5">
              <SparklesIcon size={15} className="text-accent" />
              <span className="text-sm font-semibold tracking-tight text-foreground">
                Accountings Pro
              </span>
            </div>
          </div>

          <button
            type="button"
            onClick={() => setPaletteOpen(true)}
            aria-label="Open Command Palette"
            className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-subtle bg-card px-2.5 text-xs text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
          >
            <CommandIcon size={13} />
            <span>⌘K</span>
          </button>
        </header>

        <main className="flex-1 px-4 py-6 sm:px-8 sm:py-8">{children}</main>
      </div>

      <CommandPaletteModal
        open={paletteOpen}
        items={commandItems}
        onClose={() => setPaletteOpen(false)}
      />

      <ToastViewport toasts={toasts} onDismiss={dismissToast} />
    </div>
  );
}
