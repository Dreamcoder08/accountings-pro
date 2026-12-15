export const CURRENCIES = {
  USD: "USD",
  EUR: "EUR",
  PEN: "PEN",
  MXN: "MXN",
} as const;

export type Currency = (typeof CURRENCIES)[keyof typeof CURRENCIES];

export const CURRENCY_LIST: readonly Currency[] = [
  CURRENCIES.USD,
  CURRENCIES.EUR,
  CURRENCIES.PEN,
  CURRENCIES.MXN,
];

export interface AccountPreset {
  code: string;
  name: string;
  type: string;
}

export const ACCOUNT_PRESETS: readonly AccountPreset[] = [
  { code: "1101", name: "Cash & Cash Equivalents", type: "Asset" },
  { code: "1201", name: "Accounts Receivable", type: "Asset" },
  { code: "1501", name: "Prepaid Expenses & Software", type: "Asset" },
  { code: "2101", name: "Accounts Payable", type: "Liability" },
  { code: "2201", name: "Accrued Payroll & Benefits", type: "Liability" },
  { code: "2301", name: "Taxes Payable", type: "Liability" },
  { code: "3101", name: "Retained Earnings", type: "Equity" },
  { code: "4101", name: "SaaS Subscription Revenue", type: "Revenue" },
  { code: "4102", name: "Consulting & Advisory Revenue", type: "Revenue" },
  { code: "5101", name: "Payroll Expense", type: "Expense" },
  { code: "5201", name: "Cloud Infrastructure Expense", type: "Expense" },
  { code: "5301", name: "Professional Services Expense", type: "Expense" },
];

export function getAccountName(code: string): string {
  const match = ACCOUNT_PRESETS.find((preset) => preset.code === code.trim());
  return match ? match.name : "Custom Account";
}

export function formatConfidence(confidence: number): string {
  const clamped = Math.max(0, Math.min(1, confidence));
  return `${Math.round(clamped * 100)}%`;
}

export function formatCents(cents: number, currency: string = CURRENCIES.USD): string {
  const safeCurrency = currency.trim().toUpperCase() || CURRENCIES.USD;
  const amount = cents / 100;
  try {
    return new Intl.NumberFormat("en-US", {
      style: "currency",
      currency: safeCurrency,
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    }).format(amount);
  } catch {
    return `${safeCurrency} ${amount.toFixed(2)}`;
  }
}

export function parseAmountToCents(raw: string): number {
  const normalized = raw.replaceAll(",", "").trim();
  if (normalized.length === 0) {
    return 0;
  }
  const parsed = Number(normalized);
  if (!Number.isFinite(parsed) || parsed < 0) {
    return 0;
  }
  return Math.round(parsed * 100);
}

export function formatCentsForInput(cents: number): string {
  if (cents <= 0) {
    return "";
  }
  return (cents / 100).toFixed(2);
}

export function formatRelativeTime(isoDate: string): string {
  const timestamp = Date.parse(isoDate);
  if (Number.isNaN(timestamp)) {
    return "Just now";
  }

  const diffSeconds = Math.round((Date.now() - timestamp) / 1000);
  if (diffSeconds < 45) {
    return "Just now";
  }
  const diffMinutes = Math.round(diffSeconds / 60);
  if (diffMinutes < 60) {
    return `${diffMinutes}m ago`;
  }
  const diffHours = Math.round(diffMinutes / 60);
  if (diffHours < 24) {
    return `${diffHours}h ago`;
  }
  const diffDays = Math.round(diffHours / 24);
  if (diffDays < 7) {
    return `${diffDays}d ago`;
  }

  return new Intl.DateTimeFormat("en-US", {
    month: "short",
    day: "numeric",
  }).format(new Date(timestamp));
}

export function generateEntryReference(): string {
  const now = new Date();
  const year = now.getFullYear();
  const suffix = String(Math.floor(1000 + Math.random() * 9000));
  return `JE-${year}-${suffix}`;
}
