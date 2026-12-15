import type { LedgerSummaryResponse } from "@/modules/ledger/model/ledger";
import { cn } from "@/shared/lib/cn";
import { formatCents } from "@/shared/lib/format";
import { BADGE_TONE, Badge } from "@/shared/ui/Badge";
import { BUTTON_SIZE, BUTTON_VARIANT, Button } from "@/shared/ui/Button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/shared/ui/Card";
import { EmptyState } from "@/shared/ui/EmptyState";
import {
  ActivityIcon,
  LayersIcon,
  ScaleIcon,
  SparklesIcon,
} from "@/shared/ui/Icons";
import { Skeleton } from "@/shared/ui/Skeleton";

export interface TrialBalanceViewProps {
  summary: LedgerSummaryResponse | null;
  loading: boolean;
  onAnalyzeWithCopilot: () => void;
}

export function TrialBalanceView({
  summary,
  loading,
  onAnalyzeWithCopilot,
}: Readonly<TrialBalanceViewProps>) {
  const balancedRatio =
    summary && summary.entryCount > 0
      ? Math.round((summary.balancedCount / summary.entryCount) * 100)
      : 100;

  const isTrialBalanced =
    summary !== null && summary.totalDebitCents === summary.totalCreditCents;

  const maxAccountVolume =
    summary?.accounts.reduce(
      (max, row) => Math.max(max, row.debitCents, row.creditCents),
      1,
    ) ?? 1;

  return (
    <section className="mx-auto flex w-full max-w-6xl flex-col gap-6">
      <header className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div>
          <p className="text-xs font-medium uppercase tracking-wider text-faint">
            Real-Time Financial Position
          </p>
          <h1 className="mt-1.5 font-display text-3xl leading-[1.1] font-normal tracking-tight text-foreground sm:text-[2.2rem]">
            Trial Balance &amp; Analytics
          </h1>
          <p className="mt-1.5 text-sm text-muted-foreground">
            Aggregated account balances computed directly from posted ledger
            entries.
          </p>
        </div>

        <Button
          variant={BUTTON_VARIANT.AI}
          size={BUTTON_SIZE.MD}
          onClick={onAnalyzeWithCopilot}
        >
          <SparklesIcon size={15} />
          <span>Analyze with Copilot</span>
        </Button>
      </header>

      {loading || !summary ? (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <Skeleton className="h-28" />
          <Skeleton className="h-28" />
          <Skeleton className="h-28" />
          <Skeleton className="h-28" />
        </div>
      ) : (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <Card className="p-5">
            <div className="flex items-center justify-between text-xs text-muted-foreground">
              <span>Total Posted Volume</span>
              <ScaleIcon size={15} className="text-accent" />
            </div>
            <p className="mt-3 font-mono text-2xl font-semibold tracking-tight tabular-nums text-foreground">
              {formatCents(summary.totalDebitCents)}
            </p>
            <p className="mt-1 text-xs text-faint">
              Across {summary.entryCount} posted journal{" "}
              {summary.entryCount === 1 ? "entry" : "entries"}
            </p>
          </Card>

          <Card className="p-5">
            <div className="flex items-center justify-between text-xs text-muted-foreground">
              <span>Balanced Integrity</span>
              <ActivityIcon size={15} className="text-positive" />
            </div>
            <p className="mt-3 font-mono text-2xl font-semibold tracking-tight tabular-nums text-positive">
              {balancedRatio}%
            </p>
            <p className="mt-1 text-xs text-faint">
              {summary.balancedCount} of {summary.entryCount} entries verified
            </p>
          </Card>

          <Card className="p-5">
            <div className="flex items-center justify-between text-xs text-muted-foreground">
              <span>Active Accounts</span>
              <LayersIcon size={15} className="text-info" />
            </div>
            <p className="mt-3 font-mono text-2xl font-semibold tracking-tight tabular-nums text-foreground">
              {summary.activeAccountCount}
            </p>
            <p className="mt-1 text-xs text-faint">
              Accounts with posted ledger activity
            </p>
          </Card>

          <Card className="p-5">
            <div className="flex items-center justify-between text-xs text-muted-foreground">
              <span>Validation Engine</span>
              <Badge tone={isTrialBalanced ? BADGE_TONE.SUCCESS : BADGE_TONE.DANGER}>
                {isTrialBalanced ? "In Balance" : "Variance"}
              </Badge>
            </div>
            <p className="mt-3 font-mono text-lg font-semibold tracking-tight text-foreground">
              {summary.engine}
            </p>
            <p className="mt-1 text-xs text-faint">
              Hexagonal port · Rust-ready
            </p>
          </Card>
        </div>
      )}

      <Card>
        <CardHeader className="border-b border-subtle">
          <div>
            <CardTitle>Account Trial Balance</CardTitle>
            <CardDescription className="mt-1">
              Debit and credit totals per account code with proportional volume
              indicators.
            </CardDescription>
          </div>
          {summary ? (
            <Badge tone={isTrialBalanced ? BADGE_TONE.SUCCESS : BADGE_TONE.DANGER}>
              Δ{" "}
              <span className="font-mono tabular-nums">
                {formatCents(
                  Math.abs(summary.totalDebitCents - summary.totalCreditCents),
                )}
              </span>
            </Badge>
          ) : null}
        </CardHeader>

        <CardContent className="pt-4">
          {loading ? (
            <div className="flex flex-col gap-2">
              <Skeleton className="h-11" />
              <Skeleton className="h-11" />
              <Skeleton className="h-11" />
            </div>
          ) : !summary || summary.accounts.length === 0 ? (
            <EmptyState
              icon={<ScaleIcon size={20} />}
              title="No trial balance activity yet"
              description="Post your first journal entry in the Ledger Studio to generate a live trial balance."
            />
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full min-w-[680px] border-collapse text-left text-xs">
                <thead>
                  <tr className="border-b border-subtle text-[11px] font-medium uppercase tracking-wider text-faint">
                    <th className="py-2.5 pr-3">Code</th>
                    <th className="py-2.5 pr-3">Account Name</th>
                    <th className="w-44 py-2.5 pr-4">Volume Mix</th>
                    <th className="py-2.5 pr-3 text-right">Total Debits</th>
                    <th className="py-2.5 pr-3 text-right">Total Credits</th>
                    <th className="py-2.5 text-right">Net Balance</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-subtle">
                  {summary.accounts.map((row) => {
                    const debitPct = Math.round(
                      (row.debitCents / maxAccountVolume) * 100,
                    );
                    const creditPct = Math.round(
                      (row.creditCents / maxAccountVolume) * 100,
                    );
                    return (
                      <tr
                        key={row.accountCode}
                        className="transition-colors hover:bg-subtle-fill"
                      >
                        <td className="py-3 pr-3 font-mono font-semibold text-ink">
                          {row.accountCode}
                        </td>
                        <td className="py-3 pr-3 font-medium text-ink">
                          {row.accountName}
                        </td>
                        <td className="py-3 pr-4">
                          <div className="flex flex-col gap-1">
                            <div className="h-1.5 w-full overflow-hidden rounded-full bg-subtle-fill">
                              <div
                                className="h-full rounded-full bg-info transition-all duration-300"
                                style={{ width: `${debitPct}%` }}
                              />
                            </div>
                            <div className="h-1.5 w-full overflow-hidden rounded-full bg-subtle-fill">
                              <div
                                className="h-full rounded-full bg-positive transition-all duration-300"
                                style={{ width: `${creditPct}%` }}
                              />
                            </div>
                          </div>
                        </td>
                        <td className="py-3 pr-3 text-right font-mono tabular-nums text-info">
                          {formatCents(row.debitCents)}
                        </td>
                        <td className="py-3 pr-3 text-right font-mono tabular-nums text-positive">
                          {formatCents(row.creditCents)}
                        </td>
                        <td
                          className={cn(
                            "py-3 text-right font-mono font-semibold tabular-nums",
                            row.netBalanceCents > 0
                              ? "text-foreground"
                              : row.netBalanceCents < 0
                                ? "text-muted-foreground"
                                : "text-faint",
                          )}
                        >
                          {formatCents(row.netBalanceCents)}
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
                <tfoot>
                  <tr className="border-t border-strong bg-elevated/40 font-semibold">
                    <td className="py-3 pr-3 text-ink" colSpan={3}>
                      Trial Balance Totals
                    </td>
                    <td className="py-3 pr-3 text-right font-mono tabular-nums text-info">
                      {formatCents(summary.totalDebitCents)}
                    </td>
                    <td className="py-3 pr-3 text-right font-mono tabular-nums text-positive">
                      {formatCents(summary.totalCreditCents)}
                    </td>
                    <td className="py-3 text-right font-mono tabular-nums text-positive">
                      {formatCents(
                        summary.totalDebitCents - summary.totalCreditCents,
                      )}
                    </td>
                  </tr>
                </tfoot>
              </table>
            </div>
          )}
        </CardContent>
      </Card>
    </section>
  );
}
