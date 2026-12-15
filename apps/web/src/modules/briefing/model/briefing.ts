import type { PeriodStatus } from "@/modules/ledger/model/ledger";

export const BRIEFING_SEVERITIES = {
  INFO: "info",
  WARNING: "warning",
  CRITICAL: "critical",
} as const;

export type BriefingSeverity =
  (typeof BRIEFING_SEVERITIES)[keyof typeof BRIEFING_SEVERITIES];

export interface BriefingAction {
  id: string;
  title: string;
  description: string;
  severity: BriefingSeverity;
  targetRoute: string;
  ctaLabel: string;
}

export interface ExecutiveBriefing {
  activePeriod: string;
  periodStatus: PeriodStatus;
  closeReadinessScore: number;
  openExceptionsCount: number;
  postedEntriesCount: number;
  reversedEntriesCount: number;
  totalVolumeCents: number;
  cashBalanceCents: number;
  balanced: boolean;
  summary: string;
  actions: BriefingAction[];
  generatedAt: string;
}
