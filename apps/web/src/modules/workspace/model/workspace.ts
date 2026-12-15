export const WORKSPACE_VIEWS = {
  COPILOT: "copilot",
  LEDGER: "ledger",
  TRIAL_BALANCE: "trial-balance",
  TEMPLATES: "templates",
} as const;

export type WorkspaceView =
  (typeof WORKSPACE_VIEWS)[keyof typeof WORKSPACE_VIEWS];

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

export interface HealthResponse {
  status: string;
}

export interface CommandPaletteItem {
  id: string;
  group: string;
  label: string;
  description: string;
  keywords: string;
  onSelect: () => void;
}
