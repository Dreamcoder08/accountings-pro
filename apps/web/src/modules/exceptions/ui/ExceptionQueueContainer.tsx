import { useState } from "react";
import { resolveException } from "@/modules/exceptions/api/exceptions-api";
import {
  EXCEPTION_ACTIONS,
  EXCEPTION_FILTERS,
  EXCEPTION_SEVERITIES,
  EXCEPTION_STATUSES,
  type AccountingException,
  type ExceptionAction,
  type ExceptionFilter,
  type ExceptionSeverity,
  type ExceptionStatus,
} from "@/modules/exceptions/model/exception";
import { cn } from "@/shared/lib/cn";
import {
  formatCents,
  formatConfidence,
  formatRelativeTime,
} from "@/shared/lib/format";
import { BADGE_TONE, Badge, type BadgeTone } from "@/shared/ui/Badge";
import { BUTTON_SIZE, BUTTON_VARIANT, Button } from "@/shared/ui/Button";
import { Card } from "@/shared/ui/Card";
import { EmptyState } from "@/shared/ui/EmptyState";
import {
  CheckIcon,
  ShieldAlertIcon,
  ShieldCheckIcon,
  XIcon,
} from "@/shared/ui/Icons";
import { Skeleton } from "@/shared/ui/Skeleton";
import { TOAST_TONE, type ToastTone } from "@/shared/ui/Toast";

export interface ExceptionQueueContainerProps {
  exceptions: readonly AccountingException[];
  loading: boolean;
  onExceptionsMutated: () => Promise<void>;
  onNotify: (title: string, description: string, tone: ToastTone) => void;
}

const FILTER_OPTIONS: readonly { id: ExceptionFilter; label: string }[] = [
  { id: EXCEPTION_FILTERS.OPEN, label: "Open" },
  { id: EXCEPTION_FILTERS.APPROVED, label: "Approved" },
  { id: EXCEPTION_FILTERS.DISMISSED, label: "Dismissed" },
  { id: EXCEPTION_FILTERS.ALL, label: "All" },
];

const SEVERITY_TONES: Record<ExceptionSeverity, BadgeTone> = {
  [EXCEPTION_SEVERITIES.HIGH]: BADGE_TONE.DANGER,
  [EXCEPTION_SEVERITIES.MEDIUM]: BADGE_TONE.WARNING,
  [EXCEPTION_SEVERITIES.LOW]: BADGE_TONE.INFO,
};

const STATUS_TONES: Record<ExceptionStatus, BadgeTone> = {
  [EXCEPTION_STATUSES.OPEN]: BADGE_TONE.WARNING,
  [EXCEPTION_STATUSES.APPROVED]: BADGE_TONE.SUCCESS,
  [EXCEPTION_STATUSES.DISMISSED]: BADGE_TONE.NEUTRAL,
};

const RULE_LABELS: Record<string, string> = {
  low_confidence: "Low Confidence",
  high_value: "High Value Threshold",
  duplicate_suspected: "Potential Duplicate",
  unusual_account: "Unusual Account Mix",
};

export function ExceptionQueueContainer({
  exceptions,
  loading,
  onExceptionsMutated,
  onNotify,
}: Readonly<ExceptionQueueContainerProps>) {
  const [filter, setFilter] = useState<ExceptionFilter>(EXCEPTION_FILTERS.OPEN);
  const [notesById, setNotesById] = useState<Record<string, string>>({});
  const [resolvingId, setResolvingId] = useState<string | null>(null);

  const visibleExceptions = exceptions.filter((item) => {
    if (filter === EXCEPTION_FILTERS.ALL) {
      return true;
    }
    return item.status === filter;
  });

  function countByFilter(target: ExceptionFilter): number {
    if (target === EXCEPTION_FILTERS.ALL) {
      return exceptions.length;
    }
    return exceptions.filter((item) => item.status === target).length;
  }

  async function handleResolve(
    item: AccountingException,
    action: ExceptionAction,
  ) {
    setResolvingId(item.id);
    try {
      const note = notesById[item.id] ?? "";
      await resolveException(item.id, action, note);
      setNotesById((prev) => {
        const next = { ...prev };
        delete next[item.id];
        return next;
      });
      await onExceptionsMutated();
      onNotify(
        action === EXCEPTION_ACTIONS.APPROVE
          ? "Exception approved"
          : "Exception dismissed",
        `${item.entryReference} marked as ${action === EXCEPTION_ACTIONS.APPROVE ? "approved" : "dismissed"}.`,
        action === EXCEPTION_ACTIONS.APPROVE
          ? TOAST_TONE.SUCCESS
          : TOAST_TONE.INFO,
      );
    } catch (err) {
      onNotify(
        "Unable to resolve exception",
        err instanceof Error ? err.message : "Unexpected API error.",
        TOAST_TONE.ERROR,
      );
    } finally {
      setResolvingId(null);
    }
  }

  return (
    <section className="mx-auto flex w-full max-w-6xl flex-col gap-6">
      <header className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div>
          <p className="text-xs font-medium uppercase tracking-wider text-faint">
            Governed Autonomy Controls
          </p>
          <h1 className="mt-1.5 font-display text-3xl leading-[1.1] font-normal tracking-tight text-foreground sm:text-[2.2rem]">
            Exception Queue
          </h1>
          <p className="mt-1.5 text-sm text-muted-foreground">
            Human-in-the-loop review for low-confidence AI drafts, high-value
            postings, and suspected duplicate journal entries.
          </p>
        </div>

        <Badge
          tone={
            countByFilter(EXCEPTION_FILTERS.OPEN) > 0
              ? BADGE_TONE.WARNING
              : BADGE_TONE.SUCCESS
          }
        >
          <ShieldAlertIcon size={12} />
          <span>{countByFilter(EXCEPTION_FILTERS.OPEN)} Open Exceptions</span>
        </Badge>
      </header>

      <div className="flex flex-wrap items-center gap-1.5 rounded-2xl border border-subtle bg-card p-2.5 shadow-card">
        {FILTER_OPTIONS.map((option) => (
          <button
            key={option.id}
            type="button"
            onClick={() => setFilter(option.id)}
            className={cn(
              "cursor-pointer rounded-xl px-3 py-1.5 text-xs font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50",
              filter === option.id
                ? "bg-primary text-primary-foreground shadow-2xs"
                : "text-muted-foreground hover:bg-subtle-fill hover:text-foreground",
            )}
          >
            {option.label} ({countByFilter(option.id)})
          </button>
        ))}
      </div>

      {loading ? (
        <div className="flex flex-col gap-3">
          <Skeleton className="h-36" />
          <Skeleton className="h-36" />
        </div>
      ) : visibleExceptions.length === 0 ? (
        <EmptyState
          icon={<ShieldCheckIcon size={20} />}
          title={
            filter === EXCEPTION_FILTERS.OPEN
              ? "No open exceptions"
              : "No exceptions in this view"
          }
          description={
            filter === EXCEPTION_FILTERS.OPEN
              ? "Every posted entry currently passes governed autonomy confidence and threshold controls."
              : "Switch tabs above to inspect open or resolved governance exceptions."
          }
        />
      ) : (
        <div className="flex flex-col gap-3">
          {visibleExceptions.map((item) => {
            const isOpen = item.status === EXCEPTION_STATUSES.OPEN;
            const isResolving = resolvingId === item.id;
            const confidenceTone =
              item.confidence >= 0.85
                ? BADGE_TONE.SUCCESS
                : item.confidence >= 0.7
                  ? BADGE_TONE.INFO
                  : BADGE_TONE.WARNING;

            return (
              <Card key={item.id} className="p-5">
                <div className="flex flex-col justify-between gap-4 lg:flex-row lg:items-start">
                  <div className="min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <Badge tone={SEVERITY_TONES[item.severity]}>
                        {item.severity} severity
                      </Badge>
                      <Badge tone={STATUS_TONES[item.status]}>
                        {item.status}
                      </Badge>
                      <Badge tone={confidenceTone}>
                        Confidence {formatConfidence(item.confidence)}
                      </Badge>
                      <span className="rounded-md border border-subtle bg-background px-2 py-0.5 font-mono text-[11px] text-muted-foreground">
                        {RULE_LABELS[item.ruleCode] ?? item.ruleCode}
                      </span>
                    </div>

                    <div className="mt-3 flex flex-wrap items-baseline gap-2.5">
                      <h2 className="text-base font-semibold tracking-tight text-foreground">
                        {item.title}
                      </h2>
                      <span className="font-mono text-xs text-faint">
                        Entry {item.entryReference} ·{" "}
                        {formatRelativeTime(item.createdAt)}
                      </span>
                    </div>

                    <div className="mt-3 rounded-xl border border-subtle bg-background px-3.5 py-2.5 text-xs leading-relaxed text-muted-foreground">
                      {item.reason}
                    </div>

                    {!isOpen && item.resolutionNote ? (
                      <p className="mt-2.5 text-xs text-faint">
                        <span className="font-medium text-muted-foreground">
                          Audit note:
                        </span>{" "}
                        {item.resolutionNote}
                        {item.resolvedAt
                          ? ` · Resolved ${formatRelativeTime(item.resolvedAt)}`
                          : ""}
                      </p>
                    ) : null}
                  </div>

                  <div className="flex shrink-0 flex-col items-start gap-3 lg:items-end">
                    <span className="font-mono text-lg font-semibold tabular-nums text-foreground">
                      {formatCents(item.amountCents, item.currency)}
                    </span>

                    {isOpen ? (
                      <div className="flex w-full flex-col gap-2 lg:w-72">
                        <input
                          type="text"
                          value={notesById[item.id] ?? ""}
                          onChange={(event) =>
                            setNotesById((prev) => ({
                              ...prev,
                              [item.id]: event.target.value,
                            }))
                          }
                          placeholder="Optional audit note..."
                          aria-label={`Audit note for ${item.entryReference}`}
                          className="h-8 w-full rounded-xl border border-input bg-background px-3 text-xs text-foreground placeholder:text-faint transition-colors focus-visible:border-ring focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
                        />
                        <div className="flex items-center justify-end gap-2">
                          <Button
                            variant={BUTTON_VARIANT.SECONDARY}
                            size={BUTTON_SIZE.SM}
                            disabled={isResolving}
                            onClick={() =>
                              void handleResolve(
                                item,
                                EXCEPTION_ACTIONS.DISMISS,
                              )
                            }
                          >
                            <XIcon size={13} />
                            <span>Dismiss</span>
                          </Button>
                          <Button
                            variant={BUTTON_VARIANT.PRIMARY}
                            size={BUTTON_SIZE.SM}
                            disabled={isResolving}
                            onClick={() =>
                              void handleResolve(
                                item,
                                EXCEPTION_ACTIONS.APPROVE,
                              )
                            }
                          >
                            <CheckIcon size={13} />
                            <span>
                              {isResolving ? "Saving..." : "Approve"}
                            </span>
                          </Button>
                        </div>
                      </div>
                    ) : null}
                  </div>
                </div>
              </Card>
            );
          })}
        </div>
      )}
    </section>
  );
}
