import { useNavigate } from "@tanstack/react-router";
import {
  createContext,
  use,
  useEffect,
  useState,
  type ReactNode,
} from "react";
import { fetchExecutiveBriefing } from "@/modules/briefing/api/briefing-api";
import type { ExecutiveBriefing } from "@/modules/briefing/model/briefing";
import { fetchExceptions } from "@/modules/exceptions/api/exceptions-api";
import {
  EXCEPTION_FILTERS,
  EXCEPTION_STATUSES,
  type AccountingException,
} from "@/modules/exceptions/model/exception";
import {
  fetchAccounts,
  fetchJournalEntries,
  fetchLedgerSummary,
  fetchPeriods,
} from "@/modules/ledger/api/ledger-api";
import type {
  Account,
  AccountingPeriod,
  JournalEntry,
  LedgerSummaryResponse,
  ValidateLedgerRequest,
} from "@/modules/ledger/model/ledger";
import { fetchTemplates } from "@/modules/templates/api/templates-api";
import type { Template } from "@/modules/templates/model/template";
import { fetchApiHealth } from "@/modules/workspace/api/health-api";
import {
  API_STATUS,
  STORAGE_MODES,
  THEME_MODES,
  WORKSPACE_ROUTES,
  type ApiStatus,
  type ThemeMode,
  type WorkspaceRoute,
} from "@/modules/workspace/model/workspace";
import type { ToastMessage, ToastTone } from "@/shared/ui/Toast";

const THEME_STORAGE_KEY = "accountings-pro-theme";

export interface WorkspaceContextValue {
  theme: ThemeMode;
  apiStatus: ApiStatus;
  storageMode: string;
  copilotEngine: string;
  entries: readonly JournalEntry[];
  summary: LedgerSummaryResponse | null;
  periods: readonly AccountingPeriod[];
  accounts: readonly Account[];
  templates: readonly Template[];
  briefing: ExecutiveBriefing | null;
  exceptions: readonly AccountingException[];
  openExceptionsCount: number;
  ledgerLoading: boolean;
  templatesLoading: boolean;
  briefingLoading: boolean;
  exceptionsLoading: boolean;
  draftForLedger: ValidateLedgerRequest | null;
  pendingCopilotPrompt: string | null;
  openCreateTemplateNonce: number;
  toasts: readonly ToastMessage[];
  toggleTheme: () => void;
  notify: (title: string, description: string, tone: ToastTone) => void;
  dismissToast: (id: string) => void;
  refreshLedgerData: () => Promise<void>;
  refreshTemplatesData: () => Promise<void>;
  refreshBriefingData: () => Promise<void>;
  refreshExceptionsData: () => Promise<void>;
  clearDraftForLedger: () => void;
  consumePendingCopilotPrompt: () => void;
  triggerCreateTemplate: () => void;
  handleAskCopilot: (prompt: string) => void;
  handleOpenDraftInLedger: (draft: ValidateLedgerRequest) => void;
  navigateTo: (route: WorkspaceRoute) => void;
}

const WorkspaceContext = createContext<WorkspaceContextValue | null>(null);

export function WorkspaceProvider({
  children,
}: Readonly<{ children: ReactNode }>) {
  const navigate = useNavigate();

  const [theme, setTheme] = useState<ThemeMode>(THEME_MODES.DARK);
  const [apiStatus, setApiStatus] = useState<ApiStatus>(API_STATUS.CHECKING);
  const [storageMode, setStorageMode] = useState<string>(STORAGE_MODES.MEMORY);
  const [copilotEngine, setCopilotEngine] = useState<string>("ruleengine");

  const [entries, setEntries] = useState<JournalEntry[]>([]);
  const [summary, setSummary] = useState<LedgerSummaryResponse | null>(null);
  const [periods, setPeriods] = useState<AccountingPeriod[]>([]);
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [templates, setTemplates] = useState<Template[]>([]);
  const [briefing, setBriefing] = useState<ExecutiveBriefing | null>(null);
  const [exceptions, setExceptions] = useState<AccountingException[]>([]);

  const [ledgerLoading, setLedgerLoading] = useState(true);
  const [templatesLoading, setTemplatesLoading] = useState(true);
  const [briefingLoading, setBriefingLoading] = useState(true);
  const [exceptionsLoading, setExceptionsLoading] = useState(true);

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

  async function refreshBriefingData() {
    setBriefingLoading(true);
    try {
      const nextBriefing = await fetchExecutiveBriefing();
      setBriefing(nextBriefing);
    } catch {
      // Handled gracefully by empty/health state.
    } finally {
      setBriefingLoading(false);
    }
  }

  async function refreshExceptionsData() {
    setExceptionsLoading(true);
    try {
      const nextExceptions = await fetchExceptions(EXCEPTION_FILTERS.ALL);
      setExceptions(nextExceptions);
    } catch {
      // Handled gracefully by empty/health state.
    } finally {
      setExceptionsLoading(false);
    }
  }

  async function refreshLedgerData() {
    setLedgerLoading(true);
    try {
      const [entriesRes, summaryRes, periodsRes, accountsRes] =
        await Promise.allSettled([
          fetchJournalEntries(),
          fetchLedgerSummary(),
          fetchPeriods(),
          fetchAccounts(),
        ]);

      if (entriesRes.status === "fulfilled") {
        setEntries(entriesRes.value);
      }
      if (summaryRes.status === "fulfilled") {
        setSummary(summaryRes.value);
      }
      if (periodsRes.status === "fulfilled") {
        setPeriods(periodsRes.value);
      }
      if (accountsRes.status === "fulfilled") {
        setAccounts(accountsRes.value);
      }
    } finally {
      setLedgerLoading(false);
    }
    void Promise.all([refreshBriefingData(), refreshExceptionsData()]);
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
        if (!active) {
          return;
        }
        setApiStatus(
          res.status === "ok" ? API_STATUS.ONLINE : API_STATUS.OFFLINE,
        );
        if (res.storage) {
          setStorageMode(res.storage);
        }
        if (res.copilotEngine) {
          setCopilotEngine(res.copilotEngine);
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

  function toggleTheme() {
    const nextTheme =
      theme === THEME_MODES.DARK ? THEME_MODES.LIGHT : THEME_MODES.DARK;
    setTheme(nextTheme);
    document.documentElement.dataset.theme = nextTheme;
    window.localStorage.setItem(THEME_STORAGE_KEY, nextTheme);
  }

  function navigateTo(route: WorkspaceRoute) {
    void navigate({ to: route });
  }

  function handleAskCopilot(prompt: string) {
    setPendingCopilotPrompt(prompt);
    void navigate({ to: WORKSPACE_ROUTES.COPILOT });
  }

  function handleOpenDraftInLedger(draft: ValidateLedgerRequest) {
    setDraftForLedger(draft);
    void navigate({ to: WORKSPACE_ROUTES.LEDGER });
  }

  function triggerCreateTemplate() {
    void navigate({ to: WORKSPACE_ROUTES.TEMPLATES });
    setOpenCreateTemplateNonce((prev) => prev + 1);
  }

  const openExceptionsCount = exceptions.filter(
    (item) => item.status === EXCEPTION_STATUSES.OPEN,
  ).length;

  const value: WorkspaceContextValue = {
    theme,
    apiStatus,
    storageMode,
    copilotEngine,
    entries,
    summary,
    periods,
    accounts,
    templates,
    briefing,
    exceptions,
    openExceptionsCount,
    ledgerLoading,
    templatesLoading,
    briefingLoading,
    exceptionsLoading,
    draftForLedger,
    pendingCopilotPrompt,
    openCreateTemplateNonce,
    toasts,
    toggleTheme,
    notify,
    dismissToast,
    refreshLedgerData,
    refreshTemplatesData,
    refreshBriefingData,
    refreshExceptionsData: async () => {
      await refreshExceptionsData();
      await refreshBriefingData();
    },
    clearDraftForLedger: () => setDraftForLedger(null),
    consumePendingCopilotPrompt: () => setPendingCopilotPrompt(null),
    triggerCreateTemplate,
    handleAskCopilot,
    handleOpenDraftInLedger,
    navigateTo,
  };

  return <WorkspaceContext value={value}>{children}</WorkspaceContext>;
}

export function useWorkspace(): WorkspaceContextValue {
  const ctx = use(WorkspaceContext);
  if (!ctx) {
    throw new Error("useWorkspace must be used within WorkspaceProvider");
  }
  return ctx;
}
