import { useEffect, useState } from "react";
import {
  closePeriod,
  postJournalEntry,
  reopenPeriod,
  reverseJournalEntry,
  validateLedgerEntry,
} from "@/modules/ledger/api/ledger-api";
import {
  PERIOD_STATUSES,
  type Account,
  type AccountingPeriod,
  type JournalEntry,
  type LedgerValidationResult,
  type ValidateLedgerRequest,
} from "@/modules/ledger/model/ledger";
import { AccountingPeriodsBar } from "@/modules/ledger/ui/AccountingPeriodsBar";
import { JournalEntriesList } from "@/modules/ledger/ui/JournalEntriesList";
import { LedgerValidatorForm } from "@/modules/ledger/ui/LedgerValidatorForm";
import { ReverseEntryModal } from "@/modules/ledger/ui/ReverseEntryModal";
import { ApiError } from "@/shared/lib/api-client";
import { TOAST_TONE, type ToastTone } from "@/shared/ui/Toast";

export interface LedgerValidatorContainerProps {
  entries: readonly JournalEntry[];
  periods: readonly AccountingPeriod[];
  accounts: readonly Account[];
  loading: boolean;
  initialDraft: ValidateLedgerRequest | null;
  onClearDraft: () => void;
  onLedgerMutated: () => Promise<void>;
  onNotify: (title: string, description: string, tone: ToastTone) => void;
}

export function LedgerValidatorContainer({
  entries,
  periods,
  accounts,
  loading,
  initialDraft,
  onClearDraft,
  onLedgerMutated,
  onNotify,
}: Readonly<LedgerValidatorContainerProps>) {
  const [selectedPeriod, setSelectedPeriod] = useState("2026-12");
  const [validating, setValidating] = useState(false);
  const [posting, setPosting] = useState(false);
  const [reversingId, setReversingId] = useState<string | null>(null);
  const [entryToReverse, setEntryToReverse] = useState<JournalEntry | null>(
    null,
  );
  const [mutatingPeriod, setMutatingPeriod] = useState<string | null>(null);
  const [validationResult, setValidationResult] =
    useState<LedgerValidationResult | null>(null);
  const [postError, setPostError] = useState<string | null>(null);

  useEffect(() => {
    if (periods.length === 0) {
      return;
    }
    const stillExists = periods.some((item) => item.period === selectedPeriod);
    if (!stillExists) {
      const firstOpen = periods.find(
        (item) => item.status === PERIOD_STATUSES.OPEN,
      );
      setSelectedPeriod(firstOpen?.period ?? periods[0]?.period ?? "2026-12");
    }
  }, [periods, selectedPeriod]);

  async function handleValidate(payload: ValidateLedgerRequest) {
    setValidating(true);
    setPostError(null);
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
    setPostError(null);
    try {
      const posted = await postJournalEntry(payload);
      setValidationResult(null);
      await onLedgerMutated();
      onNotify(
        "Journal entry posted",
        `${posted.reference} recorded to ${posted.period}.`,
        TOAST_TONE.SUCCESS,
      );
      return true;
    } catch (err) {
      const message =
        err instanceof Error ? err.message : "Unexpected API error.";
      const isConflict = err instanceof ApiError && err.status === 409;
      setPostError(
        isConflict
          ? `Period lock conflict (409): ${message}`
          : message,
      );
      onNotify(
        isConflict ? "Period locked (409 Conflict)" : "Unable to post entry",
        message,
        TOAST_TONE.ERROR,
      );
      return false;
    } finally {
      setPosting(false);
    }
  }

  async function handleConfirmReverse(entry: JournalEntry, reason: string) {
    setReversingId(entry.id);
    try {
      const reversal = await reverseJournalEntry(entry.id, reason);
      setEntryToReverse(null);
      await onLedgerMutated();
      onNotify(
        "Reversing entry posted",
        `${reversal.reference} reversed ${entry.reference} immutably.`,
        TOAST_TONE.INFO,
      );
    } catch (err) {
      const isConflict = err instanceof ApiError && err.status === 409;
      onNotify(
        isConflict
          ? "Reversal blocked (409 Conflict)"
          : "Unable to reverse entry",
        err instanceof Error ? err.message : "Unexpected API error.",
        TOAST_TONE.ERROR,
      );
    } finally {
      setReversingId(null);
    }
  }

  async function handleClosePeriod(period: string) {
    setMutatingPeriod(period);
    try {
      await closePeriod(period);
      await onLedgerMutated();
      onNotify(
        "Period closed",
        `Accounting period ${period} is now locked against new postings.`,
        TOAST_TONE.INFO,
      );
    } catch (err) {
      onNotify(
        "Unable to close period",
        err instanceof Error ? err.message : "Unexpected API error.",
        TOAST_TONE.ERROR,
      );
    } finally {
      setMutatingPeriod(null);
    }
  }

  async function handleReopenPeriod(period: string) {
    setMutatingPeriod(period);
    try {
      await reopenPeriod(period);
      setPostError(null);
      await onLedgerMutated();
      onNotify(
        "Period reopened",
        `Accounting period ${period} is open for posting.`,
        TOAST_TONE.SUCCESS,
      );
    } catch (err) {
      onNotify(
        "Unable to reopen period",
        err instanceof Error ? err.message : "Unexpected API error.",
        TOAST_TONE.ERROR,
      );
    } finally {
      setMutatingPeriod(null);
    }
  }

  return (
    <section className="mx-auto flex w-full max-w-6xl flex-col gap-6">
      <header>
        <p className="text-xs font-medium uppercase tracking-wider text-faint">
          General Ledger Studio
        </p>
        <h1 className="mt-1.5 font-display text-3xl leading-[1.1] font-normal tracking-tight text-foreground sm:text-[2.2rem]">
          Double-Entry Ledger
        </h1>
        <p className="mt-1.5 text-sm text-muted-foreground">
          Compose, verify, and post immutable journal entries across controlled
          accounting periods.
        </p>
      </header>

      <AccountingPeriodsBar
        periods={periods}
        selectedPeriod={selectedPeriod}
        loading={loading}
        mutatingPeriod={mutatingPeriod}
        onSelectPeriod={(period) => {
          setSelectedPeriod(period);
          setPostError(null);
        }}
        onClosePeriod={handleClosePeriod}
        onReopenPeriod={handleReopenPeriod}
      />

      <LedgerValidatorForm
        initialDraft={initialDraft}
        periods={periods}
        selectedPeriod={selectedPeriod}
        accounts={accounts}
        validating={validating}
        posting={posting}
        validationResult={validationResult}
        postError={postError}
        onPeriodChange={(period) => {
          setSelectedPeriod(period);
          setPostError(null);
        }}
        onValidate={handleValidate}
        onPost={handlePost}
        onClearDraft={onClearDraft}
      />

      <JournalEntriesList
        entries={entries}
        accounts={accounts}
        loading={loading}
        reversingId={reversingId}
        onRequestReverse={(entry) => setEntryToReverse(entry)}
      />

      <ReverseEntryModal
        entry={entryToReverse}
        submitting={
          entryToReverse !== null && reversingId === entryToReverse.id
        }
        onClose={() => setEntryToReverse(null)}
        onConfirm={handleConfirmReverse}
      />
    </section>
  );
}
