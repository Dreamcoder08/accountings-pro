import { useState } from "react";
import {
  postJournalEntry,
  validateLedgerEntry,
} from "@/modules/ledger/api/ledger-api";
import {
  PROVENANCE_SOURCES,
  type EntryProvenance,
  type LedgerValidationResult,
  type ValidateLedgerRequest,
} from "@/modules/ledger/model/ledger";
import { ApiError } from "@/shared/lib/api-client";
import { cn } from "@/shared/lib/cn";
import {
  formatCents,
  formatConfidence,
  getAccountName,
} from "@/shared/lib/format";
import { BADGE_TONE, Badge } from "@/shared/ui/Badge";
import { BUTTON_SIZE, BUTTON_VARIANT, Button } from "@/shared/ui/Button";
import {
  AlertCircleIcon,
  ArrowRightIcon,
  BookOpenIcon,
  CheckIcon,
  FileTextIcon,
} from "@/shared/ui/Icons";
import { TOAST_TONE, type ToastTone } from "@/shared/ui/Toast";

export interface DraftEntryArtifactProps {
  draft: ValidateLedgerRequest;
  confidence?: number;
  provenance?: EntryProvenance;
  onOpenInLedger: (draft: ValidateLedgerRequest) => void;
  onLedgerMutated: () => Promise<void>;
  onNotify: (title: string, description: string, tone: ToastTone) => void;
}

export function DraftEntryArtifact({
  draft,
  confidence,
  provenance,
  onOpenInLedger,
  onLedgerMutated,
  onNotify,
}: Readonly<DraftEntryArtifactProps>) {
  const [validating, setValidating] = useState(false);
  const [posting, setPosting] = useState(false);
  const [postedRef, setPostedRef] = useState<string | null>(null);
  const [validation, setValidation] = useState<LedgerValidationResult | null>(
    null,
  );

  const effectiveProvenance: EntryProvenance = provenance ??
    draft.provenance ?? {
      sourceType: PROVENANCE_SOURCES.COPILOT,
      confidence: confidence ?? 0.9,
    };

  const effectiveConfidence = confidence ?? effectiveProvenance.confidence;

  const draftWithProvenance: ValidateLedgerRequest = {
    ...draft,
    provenance: effectiveProvenance,
  };

  const confidenceGradientClass =
    effectiveConfidence >= 0.9
      ? "border-positive-border bg-linear-to-r from-positive-soft to-accent-soft text-positive"
      : effectiveConfidence >= 0.75
        ? "border-info-border bg-linear-to-r from-info-soft to-elevated text-info"
        : "border-warning-border bg-linear-to-r from-warning-soft to-negative-soft text-warning";

  const totalDebitCents = draft.lines.reduce(
    (sum, line) => sum + line.debitCents,
    0,
  );
  const totalCreditCents = draft.lines.reduce(
    (sum, line) => sum + line.creditCents,
    0,
  );
  const isBalanced =
    totalDebitCents > 0 && totalDebitCents === totalCreditCents;

  async function handleValidate() {
    setValidating(true);
    try {
      const result = await validateLedgerEntry(draftWithProvenance);
      setValidation(result);
      onNotify(
        result.balanced ? "Draft validated" : "Draft validation failed",
        result.balanced
          ? `Verified by ${result.engine} with zero variance.`
          : result.errors[0] ?? "Debits and credits do not match.",
        result.balanced ? TOAST_TONE.SUCCESS : TOAST_TONE.ERROR,
      );
    } catch (err) {
      onNotify(
        "Validation failed",
        err instanceof Error ? err.message : "Unexpected API error.",
        TOAST_TONE.ERROR,
      );
    } finally {
      setValidating(false);
    }
  }

  async function handlePost() {
    setPosting(true);
    try {
      const created = await postJournalEntry(draftWithProvenance);
      setPostedRef(created.reference);
      await onLedgerMutated();
      onNotify(
        "Posted to general ledger",
        `${created.reference} (${created.period}) is now reflected in the trial balance.`,
        TOAST_TONE.SUCCESS,
      );
    } catch (err) {
      const isConflict = err instanceof ApiError && err.status === 409;
      onNotify(
        isConflict ? "Period locked (409 Conflict)" : "Unable to post draft",
        err instanceof Error ? err.message : "Unexpected API error.",
        TOAST_TONE.ERROR,
      );
    } finally {
      setPosting(false);
    }
  }

  return (
    <div className="overflow-hidden rounded-2xl border border-strong bg-card shadow-card">
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-subtle bg-elevated/70 px-4 py-3">
        <div className="flex items-center gap-2.5">
          <div className="flex h-7 w-7 items-center justify-center rounded-lg border border-subtle bg-background text-accent">
            <BookOpenIcon size={14} />
          </div>
          <div>
            <div className="flex flex-wrap items-center gap-2">
              <span className="font-mono text-xs font-semibold text-foreground">
                {draft.reference}
              </span>
              <span className="rounded-md border border-subtle bg-background px-1.5 py-0.5 font-mono text-[11px] uppercase text-muted-foreground">
                {draft.currency}
              </span>
              {draft.period ? (
                <span className="rounded-md border border-subtle bg-background px-1.5 py-0.5 font-mono text-[11px] text-muted-foreground">
                  {draft.period}
                </span>
              ) : null}
            </div>
            <p className="text-[11px] text-faint">
              Interactive Journal Entry Artifact
            </p>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <span
            className={cn(
              "inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 font-mono text-[11px] font-medium tabular-nums",
              confidenceGradientClass,
            )}
          >
            Confidence {formatConfidence(effectiveConfidence)}
          </span>
          <Badge
            tone={
              postedRef
                ? BADGE_TONE.SUCCESS
                : isBalanced
                  ? BADGE_TONE.SUCCESS
                  : BADGE_TONE.DANGER
            }
          >
            {postedRef
              ? `Posted · ${postedRef}`
              : isBalanced
                ? "Balanced"
                : "Unbalanced"}
          </Badge>
        </div>
      </div>

      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 border-b border-subtle bg-background/70 px-4 py-2 text-[11px] text-muted-foreground">
        <span className="inline-flex items-center gap-1 font-medium text-foreground">
          <FileTextIcon size={12} className="text-accent" />
          Provenance:
        </span>
        <span className="rounded border border-subtle bg-card px-1.5 py-0.5 font-mono uppercase text-faint">
          {effectiveProvenance.sourceType}
        </span>
        {effectiveProvenance.sourceRef ? (
          <span className="font-mono text-foreground">
            {effectiveProvenance.sourceRef}
          </span>
        ) : null}
        {effectiveProvenance.reasoning ? (
          <span className="truncate text-faint">
            · {effectiveProvenance.reasoning}
          </span>
        ) : null}
      </div>

      <div className="overflow-x-auto px-4 py-3">
        <table className="w-full min-w-[460px] text-left text-xs">
          <thead>
            <tr className="border-b border-subtle text-[11px] font-medium uppercase tracking-wider text-faint">
              <th className="pb-2 pr-3">Account</th>
              <th className="pb-2 pr-3">Description</th>
              <th className="pb-2 pr-3 text-right">Debit</th>
              <th className="pb-2 text-right">Credit</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-subtle">
            {draft.lines.map((line, index) => (
              <tr key={`${draft.reference}-${line.accountCode}-${index}`}>
                <td className="py-2.5 pr-3 font-mono text-foreground">
                  {line.accountCode}{" "}
                  <span className="font-sans text-faint">
                    · {getAccountName(line.accountCode)}
                  </span>
                </td>
                <td className="py-2.5 pr-3 text-muted-foreground">
                  {line.description || "—"}
                </td>
                <td className="py-2.5 pr-3 text-right font-mono tabular-nums text-info">
                  {line.debitCents > 0
                    ? formatCents(line.debitCents, draft.currency)
                    : "—"}
                </td>
                <td className="py-2.5 text-right font-mono tabular-nums text-positive">
                  {line.creditCents > 0
                    ? formatCents(line.creditCents, draft.currency)
                    : "—"}
                </td>
              </tr>
            ))}
          </tbody>
          <tfoot>
            <tr className="border-t border-strong font-semibold">
              <td className="pt-2.5 text-muted-foreground" colSpan={2}>
                Total
              </td>
              <td className="pt-2.5 pr-3 text-right font-mono tabular-nums text-info">
                {formatCents(totalDebitCents, draft.currency)}
              </td>
              <td className="pt-2.5 text-right font-mono tabular-nums text-positive">
                {formatCents(totalCreditCents, draft.currency)}
              </td>
            </tr>
          </tfoot>
        </table>
      </div>

      {validation ? (
        <div
          className={cn(
            "mx-4 mb-3 flex items-center justify-between gap-2 rounded-xl border px-3 py-2 text-xs",
            validation.balanced
              ? "border-positive-border bg-positive-soft text-positive"
              : "border-negative-border bg-negative-soft text-negative",
          )}
        >
          <span className="flex items-center gap-1.5 font-medium">
            {validation.balanced ? (
              <CheckIcon size={14} />
            ) : (
              <AlertCircleIcon size={14} />
            )}
            {validation.balanced
              ? "Engine verified: double-entry equation balanced."
              : validation.errors[0] ?? "Validation failed."}
          </span>
          <span className="font-mono text-[11px] opacity-80">
            {validation.engine}
          </span>
        </div>
      ) : null}

      <div className="flex flex-wrap items-center justify-between gap-2 border-t border-subtle bg-elevated/40 px-4 py-3">
        <Button
          variant={BUTTON_VARIANT.GHOST}
          size={BUTTON_SIZE.SM}
          onClick={() => onOpenInLedger(draftWithProvenance)}
        >
          <span>Open in Ledger Studio</span>
          <ArrowRightIcon size={13} />
        </Button>

        <div className="flex items-center gap-2">
          <Button
            variant={BUTTON_VARIANT.SECONDARY}
            size={BUTTON_SIZE.SM}
            onClick={handleValidate}
            disabled={validating || posting}
          >
            {validating ? "Validating..." : "Validate"}
          </Button>
          <Button
            size={BUTTON_SIZE.SM}
            onClick={handlePost}
            disabled={posting || validating || postedRef !== null || !isBalanced}
          >
            {postedRef ? "Posted" : posting ? "Posting..." : "Post to Ledger"}
          </Button>
        </div>
      </div>
    </div>
  );
}
