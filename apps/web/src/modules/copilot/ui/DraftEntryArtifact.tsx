import { useState } from "react";
import {
  postJournalEntry,
  validateLedgerEntry,
} from "@/modules/ledger/api/ledger-api";
import type {
  LedgerValidationResult,
  ValidateLedgerRequest,
} from "@/modules/ledger/model/ledger";
import { cn } from "@/shared/lib/cn";
import { formatCents, getAccountName } from "@/shared/lib/format";
import { BADGE_TONE, Badge } from "@/shared/ui/Badge";
import { BUTTON_SIZE, BUTTON_VARIANT, Button } from "@/shared/ui/Button";
import {
  AlertCircleIcon,
  ArrowRightIcon,
  BookOpenIcon,
  CheckIcon,
} from "@/shared/ui/Icons";
import { TOAST_TONE, type ToastTone } from "@/shared/ui/Toast";

export interface DraftEntryArtifactProps {
  draft: ValidateLedgerRequest;
  onOpenInLedger: (draft: ValidateLedgerRequest) => void;
  onLedgerMutated: () => Promise<void>;
  onNotify: (title: string, description: string, tone: ToastTone) => void;
}

export function DraftEntryArtifact({
  draft,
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
      const result = await validateLedgerEntry(draft);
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
      const created = await postJournalEntry(draft);
      setPostedRef(created.reference);
      await onLedgerMutated();
      onNotify(
        "Posted to general ledger",
        `${created.reference} is now reflected in the trial balance.`,
        TOAST_TONE.SUCCESS,
      );
    } catch (err) {
      onNotify(
        "Unable to post draft",
        err instanceof Error ? err.message : "Unexpected API error.",
        TOAST_TONE.ERROR,
      );
    } finally {
      setPosting(false);
    }
  }

  return (
    <div className="overflow-hidden rounded-2xl border border-strong bg-surface">
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-subtle bg-elevated/70 px-4 py-3">
        <div className="flex items-center gap-2.5">
          <div className="flex h-7 w-7 items-center justify-center rounded-lg border border-subtle bg-canvas text-accent">
            <BookOpenIcon size={14} />
          </div>
          <div>
            <div className="flex items-center gap-2">
              <span className="font-mono text-xs font-semibold text-ink">
                {draft.reference}
              </span>
              <span className="rounded-md border border-subtle bg-canvas px-1.5 py-0.5 font-mono text-[10px] uppercase text-muted">
                {draft.currency}
              </span>
            </div>
            <p className="text-[11px] text-faint">
              Interactive Journal Entry Artifact
            </p>
          </div>
        </div>

        <Badge
          tone={
            postedRef
              ? BADGE_TONE.SUCCESS
              : isBalanced
                ? BADGE_TONE.SUCCESS
                : BADGE_TONE.DANGER
          }
        >
          {postedRef ? `Posted · ${postedRef}` : isBalanced ? "Balanced" : "Unbalanced"}
        </Badge>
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
                <td className="py-2.5 pr-3 font-mono text-ink">
                  {line.accountCode}{" "}
                  <span className="font-sans text-faint">
                    · {getAccountName(line.accountCode)}
                  </span>
                </td>
                <td className="py-2.5 pr-3 text-muted">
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
              <td className="pt-2.5 text-muted" colSpan={2}>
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
          onClick={() => onOpenInLedger(draft)}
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
