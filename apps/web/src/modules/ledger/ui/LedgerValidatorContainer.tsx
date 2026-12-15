import { useState } from "react";
import {
  deleteJournalEntry,
  postJournalEntry,
  validateLedgerEntry,
} from "@/modules/ledger/api/ledger-api";
import type {
  JournalEntry,
  LedgerValidationResult,
  ValidateLedgerRequest,
} from "@/modules/ledger/model/ledger";
import { JournalEntriesList } from "@/modules/ledger/ui/JournalEntriesList";
import { LedgerValidatorForm } from "@/modules/ledger/ui/LedgerValidatorForm";
import { TOAST_TONE, type ToastTone } from "@/shared/ui/Toast";

export interface LedgerValidatorContainerProps {
  entries: readonly JournalEntry[];
  loading: boolean;
  initialDraft: ValidateLedgerRequest | null;
  onClearDraft: () => void;
  onLedgerMutated: () => Promise<void>;
  onNotify: (title: string, description: string, tone: ToastTone) => void;
}

export function LedgerValidatorContainer({
  entries,
  loading,
  initialDraft,
  onClearDraft,
  onLedgerMutated,
  onNotify,
}: Readonly<LedgerValidatorContainerProps>) {
  const [validating, setValidating] = useState(false);
  const [posting, setPosting] = useState(false);
  const [deletingId, setDeletingId] = useState<string | null>(null);
  const [validationResult, setValidationResult] =
    useState<LedgerValidationResult | null>(null);

  async function handleValidate(payload: ValidateLedgerRequest) {
    setValidating(true);
    try {
      const result = await validateLedgerEntry(payload);
      setValidationResult(result);
      onNotify(
        result.balanced ? "Validation passed" : "Validation detected issues",
        result.balanced
          ? `Verified balanced entry via ${result.engine}.`
          : result.errors[0] ?? "Debits and credits must match.",
        result.balanced ? TOAST_TONE.SUCCESS : TOAST_TONE.ERROR,
      );
    } catch (err) {
      onNotify(
        "Validation request failed",
        err instanceof Error ? err.message : "Unexpected API error.",
        TOAST_TONE.ERROR,
      );
    } finally {
      setValidating(false);
    }
  }

  async function handlePost(payload: ValidateLedgerRequest): Promise<boolean> {
    setPosting(true);
    try {
      const posted = await postJournalEntry(payload);
      setValidationResult(null);
      await onLedgerMutated();
      onNotify(
        "Journal entry posted",
        `${posted.reference} recorded to the general ledger.`,
        TOAST_TONE.SUCCESS,
      );
      return true;
    } catch (err) {
      onNotify(
        "Unable to post entry",
        err instanceof Error ? err.message : "Unexpected API error.",
        TOAST_TONE.ERROR,
      );
      return false;
    } finally {
      setPosting(false);
    }
  }

  async function handleDelete(entry: JournalEntry) {
    setDeletingId(entry.id);
    try {
      await deleteJournalEntry(entry.id);
      await onLedgerMutated();
      onNotify(
        "Journal entry removed",
        `${entry.reference} was deleted from the ledger.`,
        TOAST_TONE.INFO,
      );
    } catch (err) {
      onNotify(
        "Unable to delete entry",
        err instanceof Error ? err.message : "Unexpected API error.",
        TOAST_TONE.ERROR,
      );
    } finally {
      setDeletingId(null);
    }
  }

  return (
    <section className="mx-auto flex w-full max-w-6xl flex-col gap-6">
      <header>
        <p className="text-xs font-medium uppercase tracking-wider text-faint">
          General Ledger Studio
        </p>
        <h1 className="mt-1 text-2xl font-semibold tracking-tight text-ink">
          Double-Entry Ledger
        </h1>
        <p className="mt-1 text-sm text-muted">
          Compose, verify, and post balanced multi-line journal entries with
          real-time double-entry integrity.
        </p>
      </header>

      <LedgerValidatorForm
        initialDraft={initialDraft}
        validating={validating}
        posting={posting}
        validationResult={validationResult}
        onValidate={handleValidate}
        onPost={handlePost}
        onClearDraft={onClearDraft}
      />

      <JournalEntriesList
        entries={entries}
        loading={loading}
        deletingId={deletingId}
        onDelete={handleDelete}
      />
    </section>
  );
}
