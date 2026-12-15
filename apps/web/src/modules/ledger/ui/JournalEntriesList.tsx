import { useState } from "react";
import type { JournalEntry } from "@/modules/ledger/model/ledger";
import { cn } from "@/shared/lib/cn";
import {
  formatCents,
  formatRelativeTime,
  getAccountName,
} from "@/shared/lib/format";
import { BADGE_TONE, Badge } from "@/shared/ui/Badge";
import { BUTTON_SIZE, BUTTON_VARIANT, Button } from "@/shared/ui/Button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/shared/ui/Card";
import { EmptyState } from "@/shared/ui/EmptyState";
import {
  BookOpenIcon,
  ChevronDownIcon,
  SearchIcon,
  TrashIcon,
} from "@/shared/ui/Icons";
import { Skeleton } from "@/shared/ui/Skeleton";

export interface JournalEntriesListProps {
  entries: readonly JournalEntry[];
  loading: boolean;
  deletingId: string | null;
  onDelete: (entry: JournalEntry) => Promise<void>;
}

export function JournalEntriesList({
  entries,
  loading,
  deletingId,
  onDelete,
}: Readonly<JournalEntriesListProps>) {
  const [searchQuery, setSearchQuery] = useState("");
  const [expandedId, setExpandedId] = useState<string | null>(null);

  const normalized = searchQuery.trim().toLowerCase();
  const filteredEntries = entries.filter((entry) => {
    if (normalized.length === 0) {
      return true;
    }
    if (entry.reference.toLowerCase().includes(normalized)) {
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
          <CardTitle>Posted Journal Entries</CardTitle>
          <CardDescription className="mt-1">
            Immutable double-entry ledger history synchronized with the trial
            balance.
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
            placeholder="Search reference or account..."
            aria-label="Search posted journal entries"
            className="h-8 w-full rounded-xl border border-subtle bg-canvas pr-3 pl-8 text-xs text-ink placeholder:text-faint focus:border-strong focus:outline-none"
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
              return (
                <div
                  key={entry.id}
                  className="overflow-hidden rounded-xl border border-subtle bg-canvas transition-colors hover:border-strong"
                >
                  <div className="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
                    <button
                      type="button"
                      onClick={() =>
                        setExpandedId(isExpanded ? null : entry.id)
                      }
                      className="flex min-w-0 flex-1 cursor-pointer items-center gap-3 text-left"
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
                          <span className="font-mono text-sm font-semibold text-ink">
                            {entry.reference}
                          </span>
                          <Badge tone={BADGE_TONE.SUCCESS}>Balanced</Badge>
                          <span className="font-mono text-[11px] text-faint">
                            {entry.lines.length} lines · {entry.engine}
                          </span>
                        </div>
                        <p className="mt-0.5 truncate text-xs text-muted">
                          {entry.lines
                            .map((line) => line.accountCode)
                            .join(" → ")}{" "}
                          · Posted {formatRelativeTime(entry.postedAt)}
                        </p>
                      </div>
                    </button>

                    <div className="flex items-center gap-3">
                      <span className="font-mono text-sm font-semibold tabular-nums text-ink">
                        {formatCents(entry.totalDebitCents, entry.currency)}
                      </span>
                      <Button
                        variant={BUTTON_VARIANT.GHOST}
                        size={BUTTON_SIZE.SM}
                        disabled={deletingId === entry.id}
                        onClick={() => onDelete(entry)}
                        aria-label={`Delete journal entry ${entry.reference}`}
                        className="hover:text-negative"
                      >
                        <TrashIcon size={14} />
                      </Button>
                    </div>
                  </div>

                  {isExpanded ? (
                    <div className="border-t border-subtle bg-surface/60 px-4 py-3">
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
                              <tr key={`${entry.id}-${line.accountCode}-${index}`}>
                                <td className="py-2 pr-3 font-mono text-ink">
                                  {line.accountCode}{" "}
                                  <span className="font-sans text-faint">
                                    · {getAccountName(line.accountCode)}
                                  </span>
                                </td>
                                <td className="py-2 pr-3 text-muted">
                                  {line.description || "—"}
                                </td>
                                <td className="py-2 text-right font-mono tabular-nums text-info">
                                  {line.debitCents > 0
                                    ? formatCents(line.debitCents, entry.currency)
                                    : "—"}
                                </td>
                                <td className="py-2 text-right font-mono tabular-nums text-positive">
                                  {line.creditCents > 0
                                    ? formatCents(line.creditCents, entry.currency)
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
