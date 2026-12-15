import { apiRequest } from "@/shared/lib/api-client";
import {
  ENTRY_STATUSES,
  type Account,
  type AccountListResponse,
  type AccountingPeriod,
  type AccountingPeriodListResponse,
  type JournalEntry,
  type JournalEntryListResponse,
  type LedgerSummaryResponse,
  type LedgerValidationResult,
  type ReverseEntryRequest,
  type TrialBalanceRow,
  type ValidateLedgerRequest,
} from "@/modules/ledger/model/ledger";

interface RawValidationResult {
  balanced?: boolean;
  valid?: boolean;
  totalDebitCents: number;
  totalCreditCents: number;
  differenceCents: number;
  engine: string;
  errors?: string[];
}

interface RawTrialBalanceRow {
  accountCode: string;
  accountName: string;
  debitCents?: number;
  totalDebitCents?: number;
  creditCents?: number;
  totalCreditCents?: number;
  netBalanceCents: number;
  entryCount?: number;
}

interface RawLedgerSummaryResponse {
  entryCount: number;
  balancedCount?: number;
  totalDebitCents: number;
  totalCreditCents: number;
  activeAccountCount?: number;
  balanced?: boolean;
  engine?: string;
  accounts?: RawTrialBalanceRow[];
}

function normalizeEntry(entry: JournalEntry): JournalEntry {
  return {
    ...entry,
    period: entry.period || "2026-12",
    status: entry.status ?? ENTRY_STATUSES.POSTED,
  };
}

function normalizeTrialBalanceRow(row: RawTrialBalanceRow): TrialBalanceRow {
  return {
    accountCode: row.accountCode,
    accountName: row.accountName,
    debitCents: row.debitCents ?? row.totalDebitCents ?? 0,
    creditCents: row.creditCents ?? row.totalCreditCents ?? 0,
    netBalanceCents: row.netBalanceCents,
    entryCount: row.entryCount,
  };
}

export async function validateLedgerEntry(
  payload: ValidateLedgerRequest,
): Promise<LedgerValidationResult> {
  const raw = await apiRequest<RawValidationResult>("/api/v1/ledger/validate", {
    method: "POST",
    body: JSON.stringify(payload),
  });
  return {
    balanced: raw.balanced ?? raw.valid ?? false,
    totalDebitCents: raw.totalDebitCents,
    totalCreditCents: raw.totalCreditCents,
    differenceCents: raw.differenceCents,
    engine: raw.engine,
    errors: raw.errors ?? [],
  };
}

export async function fetchJournalEntries(): Promise<JournalEntry[]> {
  const data = await apiRequest<JournalEntryListResponse>(
    "/api/v1/ledger/entries",
  );
  return data.items.map(normalizeEntry);
}

export async function postJournalEntry(
  payload: ValidateLedgerRequest,
): Promise<JournalEntry> {
  const created = await apiRequest<JournalEntry>("/api/v1/ledger/entries", {
    method: "POST",
    body: JSON.stringify(payload),
  });
  return normalizeEntry(created);
}

export async function reverseJournalEntry(
  id: string,
  reason?: string,
): Promise<JournalEntry> {
  const trimmedReason = reason?.trim();
  const payload: ReverseEntryRequest =
    trimmedReason && trimmedReason.length > 0 ? { reason: trimmedReason } : {};
  const reversed = await apiRequest<JournalEntry>(
    `/api/v1/ledger/entries/${encodeURIComponent(id)}/reverse`,
    {
      method: "POST",
      body: JSON.stringify(payload),
    },
  );
  return normalizeEntry(reversed);
}

export async function fetchLedgerSummary(): Promise<LedgerSummaryResponse> {
  const raw = await apiRequest<RawLedgerSummaryResponse>("/api/v1/ledger/summary");
  const accounts = (raw.accounts ?? []).map(normalizeTrialBalanceRow);
  const balanced =
    raw.balanced ?? raw.totalDebitCents === raw.totalCreditCents;
  return {
    entryCount: raw.entryCount,
    balancedCount: raw.balancedCount ?? (balanced ? raw.entryCount : 0),
    totalDebitCents: raw.totalDebitCents,
    totalCreditCents: raw.totalCreditCents,
    activeAccountCount: raw.activeAccountCount ?? accounts.length,
    balanced,
    engine: raw.engine ?? "go-native-v1",
    accounts,
  };
}

export async function fetchPeriods(): Promise<AccountingPeriod[]> {
  const data = await apiRequest<AccountingPeriodListResponse>(
    "/api/v1/ledger/periods",
  );
  return data.items;
}

export async function closePeriod(period: string): Promise<AccountingPeriod> {
  return apiRequest<AccountingPeriod>(
    `/api/v1/ledger/periods/${encodeURIComponent(period)}/close`,
    { method: "POST" },
  );
}

export async function reopenPeriod(period: string): Promise<AccountingPeriod> {
  return apiRequest<AccountingPeriod>(
    `/api/v1/ledger/periods/${encodeURIComponent(period)}/reopen`,
    { method: "POST" },
  );
}

export async function fetchAccounts(): Promise<Account[]> {
  const data = await apiRequest<AccountListResponse>("/api/v1/ledger/accounts");
  return data.items;
}
