import {
  PERIOD_STATUSES,
  type AccountingPeriod,
} from "@/modules/ledger/model/ledger";
import { cn } from "@/shared/lib/cn";
import { formatRelativeTime } from "@/shared/lib/format";
import { BADGE_TONE, Badge } from "@/shared/ui/Badge";
import { BUTTON_SIZE, BUTTON_VARIANT, Button } from "@/shared/ui/Button";
import { Card } from "@/shared/ui/Card";
import { LockIcon, UnlockIcon } from "@/shared/ui/Icons";
import { Skeleton } from "@/shared/ui/Skeleton";

export interface AccountingPeriodsBarProps {
  periods: readonly AccountingPeriod[];
  selectedPeriod: string;
  loading: boolean;
  mutatingPeriod: string | null;
  onSelectPeriod: (period: string) => void;
  onClosePeriod: (period: string) => Promise<void>;
  onReopenPeriod: (period: string) => Promise<void>;
}

export function AccountingPeriodsBar({
  periods,
  selectedPeriod,
  loading,
  mutatingPeriod,
  onSelectPeriod,
  onClosePeriod,
  onReopenPeriod,
}: Readonly<AccountingPeriodsBarProps>) {
  return (
    <Card className="p-4">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <p className="text-xs font-medium uppercase tracking-wider text-faint">
            Accounting Periods
          </p>
          <p className="mt-0.5 text-xs text-muted-foreground">
            Select a period for posting or lock closed periods against new
            postings and reversals.
          </p>
        </div>

        {loading ? (
          <div className="flex gap-2">
            <Skeleton className="h-9 w-40" />
            <Skeleton className="h-9 w-40" />
          </div>
        ) : periods.length === 0 ? (
          <span className="font-mono text-xs text-faint">
            Default active period: 2026-12 (Open)
          </span>
        ) : (
          <div className="flex flex-wrap items-center gap-2">
            {periods.map((item) => {
              const isOpen = item.status === PERIOD_STATUSES.OPEN;
              const isSelected = selectedPeriod === item.period;
              const isMutating = mutatingPeriod === item.period;

              return (
                <div
                  key={item.period}
                  className={cn(
                    "flex items-center gap-2.5 rounded-xl border px-3 py-2 transition-colors",
                    isSelected
                      ? "border-strong bg-elevated"
                      : "border-subtle bg-background",
                  )}
                >
                  <button
                    type="button"
                    onClick={() => onSelectPeriod(item.period)}
                    className="flex cursor-pointer items-center gap-2 text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
                    title={`Use ${item.period} in composer`}
                  >
                    <span className="font-mono text-xs font-semibold text-foreground">
                      {item.period}
                    </span>
                    <Badge
                      tone={isOpen ? BADGE_TONE.SUCCESS : BADGE_TONE.WARNING}
                    >
                      {isOpen ? (
                        <UnlockIcon size={11} />
                      ) : (
                        <LockIcon size={11} />
                      )}
                      <span>{isOpen ? "Open" : "Closed"}</span>
                    </Badge>
                  </button>

                  {isOpen ? (
                    <Button
                      variant={BUTTON_VARIANT.GHOST}
                      size={BUTTON_SIZE.SM}
                      disabled={isMutating}
                      onClick={() => onClosePeriod(item.period)}
                      className="h-7 px-2 text-[11px]"
                    >
                      {isMutating ? "Closing..." : "Close"}
                    </Button>
                  ) : (
                    <Button
                      variant={BUTTON_VARIANT.SECONDARY}
                      size={BUTTON_SIZE.SM}
                      disabled={isMutating}
                      onClick={() => onReopenPeriod(item.period)}
                      className="h-7 px-2 text-[11px]"
                      title={
                        item.closedAt
                          ? `Closed ${formatRelativeTime(item.closedAt)}`
                          : "Reopen period"
                      }
                    >
                      {isMutating ? "Reopening..." : "Reopen"}
                    </Button>
                  )}
                </div>
              );
            })}
          </div>
        )}
      </div>
    </Card>
  );
}
