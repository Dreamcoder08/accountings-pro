import {
  BRIEFING_SEVERITIES,
  type BriefingAction,
  type BriefingSeverity,
  type ExecutiveBriefing,
} from "@/modules/briefing/model/briefing";
import { PERIOD_STATUSES } from "@/modules/ledger/model/ledger";
import { WORKSPACE_ROUTES, type WorkspaceRoute } from "@/modules/workspace/model/workspace";
import { cn } from "@/shared/lib/cn";
import { formatCents, formatRelativeTime } from "@/shared/lib/format";
import { BADGE_TONE, Badge, type BadgeTone } from "@/shared/ui/Badge";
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
  ActivityIcon,
  ArrowRightIcon,
  BookOpenIcon,
  LockIcon,
  RefreshIcon,
  ScaleIcon,
  ShieldAlertIcon,
  ShieldCheckIcon,
  SparklesIcon,
  UnlockIcon,
} from "@/shared/ui/Icons";
import { Skeleton } from "@/shared/ui/Skeleton";

export interface ExecutiveBriefingViewProps {
  briefing: ExecutiveBriefing | null;
  loading: boolean;
  onRefresh: () => Promise<void>;
  onNavigate: (route: WorkspaceRoute) => void;
  onAskCopilot: (prompt: string) => void;
}

const SEVERITY_BADGE_TONE: Record<BriefingSeverity, BadgeTone> = {
  [BRIEFING_SEVERITIES.INFO]: BADGE_TONE.INFO,
  [BRIEFING_SEVERITIES.WARNING]: BADGE_TONE.WARNING,
  [BRIEFING_SEVERITIES.CRITICAL]: BADGE_TONE.DANGER,
};

const VALID_ROUTES: readonly WorkspaceRoute[] = [
  WORKSPACE_ROUTES.BRIEFING,
  WORKSPACE_ROUTES.COPILOT,
  WORKSPACE_ROUTES.LEDGER,
  WORKSPACE_ROUTES.TRIAL_BALANCE,
  WORKSPACE_ROUTES.EXCEPTIONS,
  WORKSPACE_ROUTES.TEMPLATES,
];

function resolveSafeRoute(targetRoute: string): WorkspaceRoute {
  const normalized = targetRoute.trim();
  const match = VALID_ROUTES.find((route) => route === normalized);
  return match ?? WORKSPACE_ROUTES.LEDGER;
}

function ReadinessRing({ score }: Readonly<{ score: number }>) {
  const clamped = Math.max(0, Math.min(100, score));
  const radius = 38;
  const circumference = 2 * Math.PI * radius;
  const dashOffset = circumference - (clamped / 100) * circumference;

  const strokeClass =
    clamped >= 85
      ? "text-positive"
      : clamped >= 60
        ? "text-warning"
        : "text-negative";

  return (
    <div className="relative flex h-24 w-24 shrink-0 items-center justify-center">
      <svg
        className="h-24 w-24 -rotate-90"
        viewBox="0 0 96 96"
        aria-hidden="true"
      >
        <circle
          cx="48"
          cy="48"
          r={radius}
          fill="none"
          stroke="currentColor"
          strokeWidth="7"
          className="text-subtle-fill"
        />
        <circle
          cx="48"
          cy="48"
          r={radius}
          fill="none"
          stroke="currentColor"
          strokeWidth="7"
          strokeLinecap="round"
          strokeDasharray={circumference}
          strokeDashoffset={dashOffset}
          className={cn("transition-all duration-500", strokeClass)}
        />
      </svg>
      <div className="absolute inset-0 flex flex-col items-center justify-center">
        <span className="font-mono text-xl font-semibold tabular-nums text-ink">
          {clamped}%
        </span>
      </div>
    </div>
  );
}

export function ExecutiveBriefingView({
  briefing,
  loading,
  onRefresh,
  onNavigate,
  onAskCopilot,
}: Readonly<ExecutiveBriefingViewProps>) {
  const isPeriodOpen = briefing?.periodStatus === PERIOD_STATUSES.OPEN;

  function handleActionClick(action: BriefingAction) {
    onNavigate(resolveSafeRoute(action.targetRoute));
  }

  return (
    <section className="mx-auto flex w-full max-w-6xl flex-col gap-6">
      <header className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div>
          <div className="flex flex-wrap items-center gap-2">
            <p className="text-xs font-medium uppercase tracking-wider text-faint">
              Predictive Zero-State Briefing
            </p>
            {briefing ? (
              <Badge tone={isPeriodOpen ? BADGE_TONE.SUCCESS : BADGE_TONE.WARNING}>
                {isPeriodOpen ? (
                  <UnlockIcon size={11} />
                ) : (
                  <LockIcon size={11} />
                )}
                <span className="font-mono">{briefing.activePeriod}</span>
                <span>· {isPeriodOpen ? "Open" : "Closed"}</span>
              </Badge>
            ) : null}
          </div>
          <h1 className="mt-1.5 font-display text-3xl leading-[1.1] font-normal tracking-tight text-foreground sm:text-[2.2rem]">
            Executive Briefing
          </h1>
          <p className="mt-1.5 text-sm text-muted-foreground">
            Live period close readiness, cash position, governed exceptions, and
            prioritized close actions.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <Button
            variant={BUTTON_VARIANT.SECONDARY}
            size={BUTTON_SIZE.MD}
            onClick={() => void onRefresh()}
            disabled={loading}
          >
            <RefreshIcon size={14} />
            <span>Refresh</span>
          </Button>
          <Button
            variant={BUTTON_VARIANT.AI}
            size={BUTTON_SIZE.MD}
            onClick={() =>
              onAskCopilot(
                "Prepare a period-close diagnostic and recommend any missing accruals",
              )
            }
          >
            <SparklesIcon size={15} />
            <span>Ask Copilot</span>
          </Button>
        </div>
      </header>

      {loading && !briefing ? (
        <div className="grid grid-cols-1 gap-4 lg:grid-cols-4">
          <Skeleton className="h-36 lg:col-span-2" />
          <Skeleton className="h-36" />
          <Skeleton className="h-36" />
        </div>
      ) : !briefing ? (
        <EmptyState
          icon={<ActivityIcon size={20} />}
          title="Executive briefing unavailable"
          description="Could not load live ledger briefing metrics from the Go API. Check connection or retry."
          action={
            <Button size={BUTTON_SIZE.SM} onClick={() => void onRefresh()}>
              <RefreshIcon size={13} />
              <span>Retry Briefing</span>
            </Button>
          }
        />
      ) : (
        <>
          <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-4">
            <Card className="flex items-center gap-4 p-5 md:col-span-2 lg:col-span-1">
              <ReadinessRing score={briefing.closeReadinessScore} />
              <div className="min-w-0">
                <p className="text-xs font-medium text-muted-foreground">
                  Close Readiness
                </p>
                <div className="mt-1.5 flex flex-wrap items-center gap-1.5">
                  <Badge
                    tone={
                      briefing.balanced
                        ? BADGE_TONE.SUCCESS
                        : BADGE_TONE.DANGER
                    }
                  >
                    {briefing.balanced ? "Trial Balanced" : "Variance"}
                  </Badge>
                </div>
                <p className="mt-2 text-xs text-faint">
                  Period {briefing.activePeriod} close health
                </p>
              </div>
            </Card>

            <Card className="p-5">
              <div className="flex items-center justify-between text-xs text-muted-foreground">
                <span>Cash Position (1101)</span>
                <ScaleIcon size={15} className="text-accent" />
              </div>
              <p className="mt-3 font-mono text-2xl font-semibold tracking-tight tabular-nums text-foreground">
                {formatCents(briefing.cashBalanceCents)}
              </p>
              <p className="mt-1 text-xs text-faint">
                Net Cash &amp; Equivalents
              </p>
            </Card>

            <Card className="p-5">
              <div className="flex items-center justify-between text-xs text-muted-foreground">
                <span>Posted Volume</span>
                <BookOpenIcon size={15} className="text-info" />
              </div>
              <p className="mt-3 font-mono text-2xl font-semibold tracking-tight tabular-nums text-foreground">
                {formatCents(briefing.totalVolumeCents)}
              </p>
              <p className="mt-1 font-mono text-xs tabular-nums text-faint">
                {briefing.postedEntriesCount} posted ·{" "}
                {briefing.reversedEntriesCount} reversed
              </p>
            </Card>

            <Card className="p-5">
              <div className="flex items-center justify-between text-xs text-muted-foreground">
                <span>Open Exceptions</span>
                {briefing.openExceptionsCount > 0 ? (
                  <ShieldAlertIcon size={15} className="text-warning" />
                ) : (
                  <ShieldCheckIcon size={15} className="text-positive" />
                )}
              </div>
              <p
                className={cn(
                  "mt-3 font-mono text-2xl font-semibold tracking-tight tabular-nums",
                  briefing.openExceptionsCount > 0
                    ? "text-warning"
                    : "text-positive",
                )}
              >
                {briefing.openExceptionsCount}
              </p>
              <div className="mt-1 flex items-center justify-between gap-2">
                <span className="text-xs text-faint">
                  {briefing.openExceptionsCount > 0
                    ? "Awaiting governance review"
                    : "All controls clear"}
                </span>
                {briefing.openExceptionsCount > 0 ? (
                  <button
                    type="button"
                    onClick={() => onNavigate(WORKSPACE_ROUTES.EXCEPTIONS)}
                    className="cursor-pointer text-xs font-medium text-accent hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
                  >
                    Review
                  </button>
                ) : null}
              </div>
            </Card>
          </div>

          <Card className="border-strong bg-linear-to-br from-card via-card to-elevated">
            <CardHeader className="border-b border-subtle">
              <div className="flex items-center gap-2.5">
                <div className="flex h-8 w-8 items-center justify-center rounded-xl bg-linear-to-br from-ai-from via-ai-via to-ai-to text-primary-foreground shadow-xs">
                  <SparklesIcon size={15} />
                </div>
                <div>
                  <CardTitle>AI Executive Summary</CardTitle>
                  <CardDescription className="mt-0.5">
                    Synthesized {formatRelativeTime(briefing.generatedAt)} from
                    live ledger, periods, and exception policies
                  </CardDescription>
                </div>
              </div>
              <Badge tone={BADGE_TONE.AI}>Governed Insights</Badge>
            </CardHeader>
            <CardContent className="pt-4">
              <p className="text-sm leading-relaxed text-foreground">
                {briefing.summary}
              </p>
            </CardContent>
          </Card>

          <div className="flex flex-col gap-3">
            <div className="flex items-center justify-between">
              <h2 className="text-sm font-semibold tracking-tight text-foreground">
                Prioritized Close Actions
              </h2>
              <span className="text-xs text-faint">
                {briefing.actions.length} recommended{" "}
                {briefing.actions.length === 1 ? "action" : "actions"}
              </span>
            </div>

            {briefing.actions.length === 0 ? (
              <EmptyState
                icon={<ShieldCheckIcon size={20} />}
                title="No pending close actions"
                description="All period controls are green. Use AI Copilot to ingest new invoices or inspect the trial balance."
                action={
                  <Button
                    size={BUTTON_SIZE.SM}
                    onClick={() => onNavigate(WORKSPACE_ROUTES.COPILOT)}
                  >
                    <SparklesIcon size={13} />
                    <span>Open Copilot</span>
                  </Button>
                }
              />
            ) : (
              <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
                {briefing.actions.map((action) => (
                  <Card
                    key={action.id}
                    className="flex flex-col justify-between gap-4 p-5 transition-colors hover:border-strong"
                  >
                    <div>
                      <div className="flex items-center justify-between gap-2">
                        <Badge tone={SEVERITY_BADGE_TONE[action.severity]}>
                          {action.severity}
                        </Badge>
                        <span className="font-mono text-[11px] text-faint">
                          {action.targetRoute}
                        </span>
                      </div>
                      <h3 className="mt-3 text-sm font-semibold tracking-tight text-foreground">
                        {action.title}
                      </h3>
                      <p className="mt-1 text-xs leading-relaxed text-muted-foreground">
                        {action.description}
                      </p>
                    </div>

                    <div className="flex items-center justify-end border-t border-subtle pt-3">
                      <Button
                        variant={BUTTON_VARIANT.SECONDARY}
                        size={BUTTON_SIZE.SM}
                        onClick={() => handleActionClick(action)}
                      >
                        <span>{action.ctaLabel}</span>
                        <ArrowRightIcon size={13} />
                      </Button>
                    </div>
                  </Card>
                ))}
              </div>
            )}
          </div>
        </>
      )}
    </section>
  );
}
