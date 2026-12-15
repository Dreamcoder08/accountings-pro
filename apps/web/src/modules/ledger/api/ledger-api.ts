import { apiRequest } from "@/shared/lib/api-client";
import type {
  JournalEntry,
  JournalEntryListResponse,
  LedgerSummaryResponse,
  LedgerValidationResult,
  ValidateLedgerRequest,
} from "@/modules/ledger/model/ledger";

export async function validateLedgerEntry(
  payload: ValidateLedgerRequest,
): Promise<LedgerValidationResult> {
  return apiRequest<LedgerValidationResult>("/api/v1/ledger/validate", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function fetchJournalEntries(): Promise<JournalEntry[]> {
  const data = await apiRequest<JournalEntryListResponse>(
    "/api/v1/ledger/entries",
  );
  return data.items;
}

export async function postJournalEntry(
  payload: ValidateLedgerRequest,
): Promise<JournalEntry> {
  return apiRequest<JournalEntry>("/api/v1/ledger/entries", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function deleteJournalEntry(id: string): Promise<void> {
  await apiRequest<void>(`/api/v1/ledger/entries/${encodeURIComponent(id)}`, {
    method: "DELETE",
  });
}

export async function fetchLedgerSummary(): Promise<LedgerSummaryResponse> {
  return apiRequest<LedgerSummaryResponse>("/api/v1/ledger/summary");
}
