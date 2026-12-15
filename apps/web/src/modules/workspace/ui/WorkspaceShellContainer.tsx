import { useEffect, useState } from "react";
import { CopilotCanvasContainer } from "@/modules/copilot/ui/CopilotCanvasContainer";
import {
  fetchJournalEntries,
  fetchLedgerSummary,
} from "@/modules/ledger/api/ledger-api";
import type {
  JournalEntry,
  LedgerSummaryResponse,
  ValidateLedgerRequest,
} from "@/modules/ledger/model/ledger";
import { LedgerValidatorContainer } from "@/modules/ledger/ui/LedgerValidatorContainer";
import { TrialBalanceView } from "@/modules/ledger/ui/TrialBalanceView";
import { fetchTemplates } from "@/modules/templates/api/templates-api";
import type { Template } from "@/modules/templates/model/template";
import { TemplatesCatalogContainer } from "@/modules/templates/ui/TemplatesCatalogContainer";
import { fetchApiHealth } from "@/modules/workspace/api/health-api";
import {
  API_STATUS,
  THEME_MODES,
  WORKSPACE_VIEWS,
  type ApiStatus,
  type CommandPaletteItem,
  type ThemeMode,
  type WorkspaceView,
} from "@/modules/workspace/model/workspace";
import { CommandPaletteModal } from "@/modules/workspace/ui/CommandPaletteModal";
import { Sidebar } from "@/modules/workspace/ui/Sidebar";
import { CommandIcon, SidebarIcon, SparklesIcon } from "@/shared/ui/Icons";
import {
  ToastViewport,
  type ToastMessage,
  type ToastTone,
} from "@/shared/ui/Toast";

const THEME_STORAGE_KEY = "accountings-pro-theme";

export function WorkspaceShellContainer() {
  const [activeView, setActiveView] = useState<WorkspaceView>(
    WORKSPACE_VIEWS.COPILOT,
  );
  const [sidebarCollapsed, setSidebarCollapsed] = useState(false);
  const [mobileSidebarOpen, setMobileSidebarOpen] = useState(false);
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [theme, setTheme] = useState<ThemeMode>(THEME_MODES.DARK);
  const [apiStatus, setApiStatus] = useState<ApiStatus>(API_STATUS.CHECKING);

  const [entries, setEntries] = useState<JournalEntry[]>([]);
  const [summary, setSummary] = useState<LedgerSummaryResponse | null>(null);
  const [templates, setTemplates] = useState<Template[]>([]);
  const [ledgerLoading, setLedgerLoading] = useState(true);
  const [templatesLoading, setTemplatesLoading] = useState(true);

  const [draftForLedger, setDraftForLedger] =
    useState<ValidateLedgerRequest | null>(null);
  const [pendingCopilotPrompt, setPendingCopilotPrompt] = useState<
    string | null
  >(null);
  const [openCreateTemplateNonce, setOpenCreateTemplateNonce] = useState(0);
  const [toasts, setToasts] = useState<ToastMessage[]>([]);

  function notify(title: string, description: string, tone: ToastTone) {
    const id = `toast-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`;
    setToasts((prev) => [...prev, { id, title, description, tone }]);
    window.setTimeout(() => {
      setToasts((prev) => prev.filter((item) => item.id !== id));
    }, 4200);
  }

  function dismissToast(id: string) {
    setToasts((prev) => prev.filter((item) => item.id !== id));
  }

  async function refreshLedgerData() {
    setLedgerLoading(true);
    try {
      const [nextEntries, nextSummary] = await Promise.all([
        fetchJournalEntries(),
        fetchLedgerSummary(),
      ]);
      setEntries(nextEntries);
      setSummary(nextSummary);
    } catch {
      // Health check indicator surfaces API offline status cleanly.
    } finally {
      setLedgerLoading(false);
    }
  }

  async function refreshTemplatesData() {
    setTemplatesLoading(true);
    try {
      const nextTemplates = await fetchTemplates();
      setTemplates(nextTemplates);
    } catch {
      // Handled gracefully by empty/health state.
    } finally {
      setTemplatesLoading(false);
    }
  }

  useEffect(() => {
    const stored = window.localStorage.getItem(THEME_STORAGE_KEY);
    if (stored === THEME_MODES.LIGHT || stored === THEME_MODES.DARK) {
      setTheme(stored);
      document.documentElement.dataset.theme = stored;
    } else {
      document.documentElement.dataset.theme = THEME_MODES.DARK;
    }
  }, []);

  useEffect(() => {
    let active = true;

    async function checkHealth() {
      try {
        const res = await fetchApiHealth();
        if (active) {
          setApiStatus(
            res.status === "ok" ? API_STATUS.ONLINE : API_STATUS.OFFLINE,
          );
        }
      } catch {
        if (active) {
          setApiStatus(API_STATUS.OFFLINE);
        }
      }
    }

    void checkHealth();
    void refreshLedgerData();
    void refreshTemplatesData();

    const intervalId = window.setInterval(() => {
      void checkHealth();
    }, 30000);

    return () => {
      active = false;
      window.clearInterval(intervalId);
    };
  }, []);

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

  function handleToggleTheme() {
    const nextTheme =
      theme === THEME_MODES.DARK ? THEME_MODES.LIGHT : THEME_MODES.DARK;
    setTheme(nextTheme);
    document.documentElement.dataset.theme = nextTheme;
    window.localStorage.setItem(THEME_STORAGE_KEY, nextTheme);
  }

  function handleAskCopilot(prompt: string) {
    setPendingCopilotPrompt(prompt);
    setActiveView(WORKSPACE_VIEWS.COPILOT);
  }

  function handleOpenDraftInLedger(draft: ValidateLedgerRequest) {
    setDraftForLedger(draft);
    setActiveView(WORKSPACE_VIEWS.LEDGER);
  }

  const commandItems: CommandPaletteItem[] = [
    {
      id: "nav-copilot",
      group: "View",
      label: "AI Accounting Copilot",
      description: "Draft journal entries, analyze balances, and ask accounting questions",
      keywords: "ai chat assistant copilot prompt",
      onSelect: () => setActiveView(WORKSPACE_VIEWS.COPILOT),
    },
    {
      id: "nav-ledger",
      group: "View",
      label: "Double-Entry Ledger Studio",
      description: "Compose multi-line journal entries and browse posted history",
      keywords: "journal entry debit credit post validate",
      onSelect: () => setActiveView(WORKSPACE_VIEWS.LEDGER),
    },
    {
      id: "nav-trial-balance",
      group: "View",
      label: "Trial Balance & Analytics",
      description: "Inspect real-time account balances and KPI integrity metrics",
      keywords: "trial balance kpi analytics accounts summary",
      onSelect: () => setActiveView(WORKSPACE_VIEWS.TRIAL_BALANCE),
    },
    {
      id: "nav-templates",
      group: "View",
      label: "Templates Library",
      description: "Manage standardized accounting templates across all categories",
      keywords: "templates balance cashflow tax payroll audit crud",
      onSelect: () => setActiveView(WORKSPACE_VIEWS.TEMPLATES),
    },
    {
      id: "action-new-entry",
      group: "Action",
      label: "New Journal Entry",
      description: "Jump to the multi-line Double-Entry Ledger composer",
      keywords: "create book record journal entry",
      onSelect: () => {
        setDraftForLedger(null);
        setActiveView(WORKSPACE_VIEWS.LEDGER);
      },
    },
    {
      id: "action-new-template",
      group: "Action",
      label: "Create Template",
      description: "Open the Create Template modal in the Templates Library",
      keywords: "add new template publish",
      onSelect: () => {
        setActiveView(WORKSPACE_VIEWS.TEMPLATES);
        setOpenCreateTemplateNonce((prev) => prev + 1);
      },
    },
    {
      id: "action-analyze-balance",
      group: "Copilot",
      label: "Analyze Trial Balance",
      description: "Run an AI diagnostic on current posted accounts and totals",
      keywords: "copilot inspect trial balance summary",
      onSelect: () => handleAskCopilot("Analyze current trial balance"),
    },
    {
      id: "action-draft-payroll",
      group: "Copilot",
      label: "Draft Payroll Accrual Entry",
      description: "Ask Copilot to prepare a balanced $4,500 payroll accrual entry",
      keywords: "payroll accrual draft entry salary",
      onSelect: () => handleAskCopilot("Draft a $4,500 payroll accrual entry"),
    },
    {
      id: "action-toggle-theme",
      group: "Preference",
      label: `Switch to ${theme === THEME_MODES.DARK ? "Light" : "Dark"} Mode`,
      description: "Toggle between Obsidian Dark and Daylight Alabaster themes",
      keywords: "theme dark light appearance color",
      onSelect: handleToggleTheme,
    },
  ];

  return (
    <div className="flex min-h-screen bg-canvas text-ink">
      <Sidebar
        activeView={activeView}
        collapsed={sidebarCollapsed}
        mobileOpen={mobileSidebarOpen}
        theme={theme}
        apiStatus={apiStatus}
        engineName={summary?.engine ?? "go-native-v1"}
        recentEntries={entries}
        onSelectView={setActiveView}
        onToggleCollapse={() => setSidebarCollapsed((prev) => !prev)}
        onCloseMobile={() => setMobileSidebarOpen(false)}
        onOpenCommandPalette={() => setPaletteOpen(true)}
        onToggleTheme={handleToggleTheme}
      />

      <div className="flex min-w-0 flex-1 flex-col">
        <header className="sticky top-0 z-20 flex h-14 items-center justify-between border-b border-subtle bg-canvas/85 px-4 backdrop-blur-md lg:hidden">
          <div className="flex items-center gap-2.5">
            <button
              type="button"
              onClick={() => setMobileSidebarOpen(true)}
              aria-label="Open navigation menu"
              className="inline-flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg border border-subtle bg-surface text-muted"
            >
              <SidebarIcon size={16} />
            </button>
            <div className="flex items-center gap-1.5">
              <SparklesIcon size={15} className="text-accent" />
              <span className="text-sm font-semibold tracking-tight text-ink">
                Accountings Pro
              </span>
            </div>
          </div>

          <button
            type="button"
            onClick={() => setPaletteOpen(true)}
            aria-label="Open Command Palette"
            className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-subtle bg-surface px-2.5 text-xs text-muted"
          >
            <CommandIcon size={13} />
            <span>⌘K</span>
          </button>
        </header>

        <main className="flex-1 px-4 py-6 sm:px-8 sm:py-8">
          {activeView === WORKSPACE_VIEWS.COPILOT ? (
            <CopilotCanvasContainer
              summary={summary}
              templateCount={templates.length}
              pendingPrompt={pendingCopilotPrompt}
              onConsumePendingPrompt={() => setPendingCopilotPrompt(null)}
              onOpenDraftInLedger={handleOpenDraftInLedger}
              onNavigateToTemplates={() =>
                setActiveView(WORKSPACE_VIEWS.TEMPLATES)
              }
              onLedgerMutated={refreshLedgerData}
              onNotify={notify}
            />
          ) : null}

          {activeView === WORKSPACE_VIEWS.LEDGER ? (
            <LedgerValidatorContainer
              entries={entries}
              loading={ledgerLoading}
              initialDraft={draftForLedger}
              onClearDraft={() => setDraftForLedger(null)}
              onLedgerMutated={refreshLedgerData}
              onNotify={notify}
            />
          ) : null}

          {activeView === WORKSPACE_VIEWS.TRIAL_BALANCE ? (
            <TrialBalanceView
              summary={summary}
              loading={ledgerLoading}
              onAnalyzeWithCopilot={() =>
                handleAskCopilot("Analyze current trial balance")
              }
            />
          ) : null}

          {activeView === WORKSPACE_VIEWS.TEMPLATES ? (
            <TemplatesCatalogContainer
              templates={templates}
              loading={templatesLoading}
              openCreateNonce={openCreateTemplateNonce}
              onRefreshTemplates={refreshTemplatesData}
              onAskCopilot={handleAskCopilot}
              onNotify={notify}
            />
          ) : null}
        </main>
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
