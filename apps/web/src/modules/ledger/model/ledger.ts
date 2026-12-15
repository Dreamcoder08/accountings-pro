export const ENTRY_STATUSES = {
  POSTED: "posted",
  REVERSED: "reversed",
} as const;

export type EntryStatus =
  (typeof ENTRY_STATUSES)[keyof typeof ENTRY_STATUSES];

export const PERIOD_STATUSES = {
  OPEN: "open",
  CLOSED: "closed",
} as const;

export type PeriodStatus =
  (typeof PERIOD_STATUSES)[keyof typeof PERIOD_STATUSES];

export const ACCOUNT_TYPES = {
  ASSET: "asset",
  LIABILITY: "liability",
  EQUITY: "equity",
  REVENUE: "revenue",
  EXPENSE: "expense",
} as const;

export type AccountType =
  (typeof ACCOUNT_TYPES)[keyof typeof ACCOUNT_TYPES];

export const PROVENANCE_SOURCES = {
  MANUAL: "manual",
  COPILOT: "copilot",
  DOCUMENT: "document",
  REVERSAL: "reversal",
} as const;

export type ProvenanceSourceType =
  (typeof PROVENANCE_SOURCES)[keyof typeof PROVENANCE_SOURCES];

export interface Account {
  code: string;
  name: string;
  type: AccountType;
}

export interface AccountListResponse {
  items: Account[];
}

export interface AccountingPeriod {
  period: string;
  status: PeriodStatus;
  closedAt?: string | null;
  updatedAt: string;
}

export interface AccountingPeriodListResponse {
  items: AccountingPeriod[];
}

export interface EntryProvenance {
  sourceType: ProvenanceSourceType;
  sourceRef?: string;
  confidence: number;
  reasoning?: string;
}

export interface LedgerLine {
  accountCode: string;
  description?: string;
  debitCents: number;
  creditCents: number;
}

export interface ValidateLedgerRequest {
  reference: string;
  currency: string;
  period?: string;
  lines: LedgerLine[];
  provenance?: EntryProvenance;
}

export interface LedgerValidationResult {
  balanced: boolean;
  totalDebitCents: number;
  totalCreditCents: number;
  differenceCents: number;
  engine: string;
  errors: string[];
}

export interface JournalEntry {
  id: string;
  reference: string;
  currency: string;
  period: string;
  status: EntryStatus;
  reversalOfEntryId?: string | null;
  reversedByEntryId?: string | null;
  lines: LedgerLine[];
  totalDebitCents: number;
  totalCreditCents: number;
  engine: string;
  provenance?: EntryProvenance;
  postedAt: string;
}

export interface JournalEntryListResponse {
  items: JournalEntry[];
}

export interface ReverseEntryRequest {
  reason?: string;
}

export interface TrialBalanceRow {
  accountCode: string;
  accountName: string;
  debitCents: number;
  creditCents: number;
  netBalanceCents: number;
  entryCount?: number;
}

export interface LedgerSummaryResponse {
  entryCount: number;
  balancedCount: number;
  totalDebitCents: number;
  totalCreditCents: number;
  activeAccountCount: number;
  balanced: boolean;
  engine: string;
  accounts: TrialBalanceRow[];
}

export interface EditableLedgerLine {
  id: string;
  accountCode: string;
  description: string;
  debitInput: string;
  creditInput: string;
}
