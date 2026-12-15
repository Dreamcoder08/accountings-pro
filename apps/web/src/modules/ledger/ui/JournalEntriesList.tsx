import { useState } from "react";
import {
  ENTRY_STATUSES,
  PROVENANCE_SOURCES,
  type Account,
  type JournalEntry,
} from "@/modules/ledger/model/ledger";
import { cn } from "@/shared/lib/cn";
import {
  formatCents,
  formatConfidence,
  formatRelativeTime,
  getAccountName,
} from "@/shared/lib/format";
import { BADGE_TONE, Badge } from "@/shared/ui/Badge";
import { BUTTON_SIZE, BUTTON_VARIANT, Button } from "@/shared/ui/Button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/shared/ui/Card";
import { EmptyState } from "@/shared/ui/EmptyState";
import {
  BookOpenIcon,
  ChevronDownIcon,
  RotateCcwIcon,
  SearchIcon,
} from "@/shared/ui/Icons";
import { Skeleton } from "@/shared/ui/Skeleton";

export interface JournalEntriesListProps {
  entries: readonly JournalEntry[];
  accounts?: readonly Account[];
  loading: boolean;
  reversingId: string | null;
  onRequestReverse: (entry: JournalEntry) => void;
}

function resolveAccountLabel(
  code: string,
  accounts: readonly Account[],
): string {
  const match = accounts.find((account) => account.code === code.trim());
  return match ? match.name : getAccountName(code);
}

export function JournalEntriesList({
  entries,
  accounts = [],
  loading,
  reversingId,
  onRequestReverse,
}: Readonly<JournalEntriesListProps>) {
  const [searchQuery, setSearchQuery] = useState("");
  const [expandedId, setExpandedId] = useState<string | null>(null);

  const normalized = searchQuery.trim().toLowerCase();
  const filteredEntries = entries.filter((entry) => {
    if (normalized.length === 0) {
      return true;
    }
    if (
      entry.reference.toLowerCase().includes(normalized) ||
      entry.period.toLowerCase().includes(normalized)
    ) {
      return true;
    }
    return entry.lines.some(
      (line) =>
        line.accountCode.toLowerCase().includes(normalized) ||
        (line.description ?? "").toLowerCase().includes(normalized),
    );
  });

  return (
    <Card>
      <CardHeader className="flex-col gap-3 border-b border-subtle sm:flex-row sm:items-center">
        <div>
          <CardTitle>Immutable Journal Entries</CardTitle>
          <CardDescription className="mt-1">
            Append-only double-entry ledger history with reversing-entry audit
            lineage and provenance.
          </CardDescription>
        </div>

        <div className="relative w-full sm:w-64">
          <SearchIcon
            size={14}
            className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-faint"
          />
          <input
            type="search"
            value={searchQuery}
            onChange={(event) => setSearchQuery(event.target.value)}
            placeholder="Search reference, period, or code..."
            aria-label="Search posted journal entries"
            className="h-8 w-full rounded-xl border border-input bg-background pr-3 pl-8 text-xs text-foreground placeholder:text-faint transition-colors focus-visible:border-ring focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
          />
        </div>
      </CardHeader>

      <CardContent className="pt-4">
        {loading ? (
          <div className="flex flex-col gap-2.5">
            <Skeleton className="h-14" />
            <Skeleton className="h-14" />
            <Skeleton className="h-14" />
          </div>
        ) : filteredEntries.length === 0 ? (
          <EmptyState
            icon={<BookOpenIcon size={20} />}
            title="No posted journal entries"
            description="Validate and post a balanced journal entry above, or draft one instantly with the AI Copilot."
          />
        ) : (
          <div className="flex flex-col gap-2">
            {filteredEntries.map((entry) => {
              const isExpanded = expandedId === entry.id;
              const isReversed =
                entry.status === ENTRY_STATUSES.REVERSED ||
                Boolean(entry.reversedByEntryId);
              const isReversal = Boolean(entry.reversalOfEntryId);
              const provenance = entry.provenance;
              const confidenceTone =
                provenance && provenance.confidence >= 0.85
                  ? BADGE_TONE.SUCCESS
                  : provenance && provenance.confidence >= 0.7
                    ? BADGE_TONE.INFO
                    : BADGE_TONE.WARNING;

              return (
                <div
                  key={entry.id}
                  className={cn(
                    "overflow-hidden rounded-xl border bg-canvas transition-colors hover:border-strong",
                    isReversed ? "border-subtle opacity-85" : "border-subtle",
                  )}
                >
                  <div className="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
                    <button
                      type="button"
                      onClick={() =>
                        setExpandedId(isExpanded ? null : entry.id)
                      }
                      className="flex min-w-0 flex-1 cursor-pointer items-center gap-3 rounded-lg text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
                    >
                      <ChevronDownIcon
                        size={15}
                        className={cn(
                          "shrink-0 text-faint transition-transform duration-150",
                          isExpanded && "rotate-180 text-ink",
                        )}
                      />
                      <div className="min-w-0">
                        <div className="flex flex-wrap items-center gap-2">
                          <span
                            className={cn(
                              "font-mono text-sm font-semibold text-ink",
                              isReversed && "line-through opacity-75",
                            )}
                          >
                            {entry.reference}
                          </span>

                          {isReversed ? (
                            <Badge tone={BADGE_TONE.WARNING}>Reversed</Badge>
                          ) : isReversal ? (
                            <Badge tone={BADGE_TONE.INFO}>Reversal</Badge>
                          ) : (
                            <Badge tone={BADGE_TONE.SUCCESS}>Posted</Badge>
                          )}

                          <span className="rounded-md border border-subtle bg-card px-1.5 py-0.5 font-mono text-[11px] text-muted-foreground">
                            {entry.period}
                          </span>

                          {provenance ? (
                            <Badge tone={confidenceTone} className="py-0 text-[11px]">
                              <span className="uppercase">
                                {provenance.sourceType}
                              </span>
                              {provenance.sourceType !==
                              PROVENANCE_SOURCES.MANUAL ? (
                                <span>
                                  · {formatConfidence(provenance.confidence)}
                                </span>
                              ) : null}
                            </Badge>
                          ) : null}

                          {entry.reversalOfEntryId ? (
                            <span className="rounded-md border border-info-border bg-info-soft px-1.5 py-0.5 font-mono text-[11px] text-info">
                              Reversal of {entry.reversalOfEntryId}
                            </span>
                          ) : null}

                          {entry.reversedByEntryId ? (
                            <span className="rounded-md border border-warning-border bg-warning-soft px-1.5 py-0.5 font-mono text-[11px] text-warning">
                              Reversed by {entry.reversedByEntryId}
                            </span>
                          ) : null}
                        </div>

                        <p className="mt-0.5 truncate text-xs text-muted-foreground">
                          {entry.lines
                            .map((line) => line.accountCode)
                            .join(" → ")}{" "}
                          · {entry.lines.length} lines · {entry.engine} · Posted{" "}
                          {formatRelativeTime(entry.postedAt)}
                        </p>
                      </div>
                    </button>

                    <div className="flex items-center gap-3">
                      <span className="font-mono text-sm font-semibold tabular-nums text-foreground">
                        {formatCents(entry.totalDebitCents, entry.currency)}
                      </span>
                      {!isReversed ? (
                        <Button
                          variant={BUTTON_VARIANT.SECONDARY}
                          size={BUTTON_SIZE.SM}
                          disabled={reversingId === entry.id}
                          onClick={() => onRequestReverse(entry)}
                          aria-label={`Reverse journal entry ${entry.reference}`}
                          className="hover:border-negative-border hover:text-negative"
                        >
                          <RotateCcwIcon size={13} />
                          <span>
                            {reversingId === entry.id
                              ? "Reversing..."
                              : "Reverse"}
                          </span>
                        </Button>
                      ) : null}
                    </div>
                  </div>

                  {isExpanded ? (
                    <div className="border-t border-subtle bg-card/60 px-4 py-3">
                      {provenance &&
                      (provenance.sourceRef || provenance.reasoning) ? (
                        <div className="mb-3 rounded-xl border border-subtle bg-background px-3 py-2 text-xs text-muted-foreground">
                          <span className="font-medium text-foreground">
                            Provenance:
                          </span>{" "}
                          <span className="font-mono uppercase text-faint">
                            {provenance.sourceType}
                          </span>
                          {provenance.sourceRef ? (
                            <span className="font-mono text-muted-foreground">
                              {" "}
                              ({provenance.sourceRef})
                            </span>
                          ) : null}
                          {provenance.reasoning ? (
                            <span className="text-muted-foreground">
                              {" "}
                              — {provenance.reasoning}
                            </span>
                          ) : null}
                        </div>
                      ) : null}

                      <div className="overflow-x-auto">
                        <table className="w-full min-w-[480px] text-left text-xs">
                          <thead>
                            <tr className="text-[11px] uppercase tracking-wider text-faint">
                              <th className="pb-2">Account</th>
                              <th className="pb-2">Description</th>
                              <th className="pb-2 text-right">Debit</th>
                              <th className="pb-2 text-right">Credit</th>
                            </tr>
                          </thead>
                          <tbody className="divide-y divide-subtle">
                            {entry.lines.map((line, index) => (
                              <tr
                                key={`${entry.id}-${line.accountCode}-${index}`}
                              >
                                <td className="py-2 pr-3 font-mono text-foreground">
                                  {line.accountCode}{" "}
                                  <span className="font-sans text-faint">
                                    · {resolveAccountLabel(line.accountCode, accounts)}
                                  </span>
                                </td>
                                <td className="py-2 pr-3 text-muted-foreground">
                                  {line.description || "—"}
                                </td>
                                <td className="py-2 text-right font-mono tabular-nums text-info">
                                  {line.debitCents > 0
                                    ? formatCents(line.debitCents, entry.currency)
                                    : "—"}
                                </td>
                                <td className="py-2 text-right font-mono tabular-nums text-positive">
                                  {line.creditCents > 0
                                    ? formatCents(
                                        line.creditCents,
                                        entry.currency,
                                      )
                                    : "—"}
                                </td>
                              </tr>
                            ))}
                          </tbody>
                        </table>
                      </div>
                    </div>
                  ) : null}
                </div>
              );
            })}
          </div>
        )}
      </CardContent>
    </Card>
  );
}
