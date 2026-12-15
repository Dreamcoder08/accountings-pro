export const WORKSPACE_ROUTES = {
  BRIEFING: "/",
  COPILOT: "/copilot",
  LEDGER: "/ledger",
  TRIAL_BALANCE: "/trial-balance",
  EXCEPTIONS: "/exceptions",
  TEMPLATES: "/templates",
} as const;

export type WorkspaceRoute =
  (typeof WORKSPACE_ROUTES)[keyof typeof WORKSPACE_ROUTES];

export const THEME_MODES = {
  DARK: "dark",
  LIGHT: "light",
} as const;

export type ThemeMode = (typeof THEME_MODES)[keyof typeof THEME_MODES];

export const API_STATUS = {
  CHECKING: "checking",
  ONLINE: "online",
  OFFLINE: "offline",
} as const;

export type ApiStatus = (typeof API_STATUS)[keyof typeof API_STATUS];

export const STORAGE_MODES = {
  MEMORY: "memory",
  POSTGRES: "postgres",
} as const;

export type StorageMode =
  (typeof STORAGE_MODES)[keyof typeof STORAGE_MODES];

export interface HealthResponse {
  status: string;
  storage?: StorageMode | string;
  copilotEngine?: string;
}

export interface CommandPaletteItem {
  id: string;
  group: string;
  label: string;
  description: string;
  keywords: string;
  onSelect: () => void;
}
