export const EXCEPTION_STATUSES = {
  OPEN: "open",
  APPROVED: "approved",
  DISMISSED: "dismissed",
} as const;

export type ExceptionStatus =
  (typeof EXCEPTION_STATUSES)[keyof typeof EXCEPTION_STATUSES];

export const EXCEPTION_FILTERS = {
  OPEN: "open",
  APPROVED: "approved",
  DISMISSED: "dismissed",
  ALL: "all",
} as const;

export type ExceptionFilter =
  (typeof EXCEPTION_FILTERS)[keyof typeof EXCEPTION_FILTERS];

export const EXCEPTION_SEVERITIES = {
  LOW: "low",
  MEDIUM: "medium",
  HIGH: "high",
} as const;

export type ExceptionSeverity =
  (typeof EXCEPTION_SEVERITIES)[keyof typeof EXCEPTION_SEVERITIES];

export const EXCEPTION_RULE_CODES = {
  LOW_CONFIDENCE: "low_confidence",
  HIGH_VALUE: "high_value",
  DUPLICATE_SUSPECTED: "duplicate_suspected",
  UNUSUAL_ACCOUNT: "unusual_account",
} as const;

export type ExceptionRuleCode =
  (typeof EXCEPTION_RULE_CODES)[keyof typeof EXCEPTION_RULE_CODES];

export const EXCEPTION_ACTIONS = {
  APPROVE: "approve",
  DISMISS: "dismiss",
} as const;

export type ExceptionAction =
  (typeof EXCEPTION_ACTIONS)[keyof typeof EXCEPTION_ACTIONS];

export interface AccountingException {
  id: string;
  entryId: string;
  entryReference: string;
  ruleCode: ExceptionRuleCode;
  severity: ExceptionSeverity;
  confidence: number;
  amountCents: number;
  currency: string;
  title: string;
  reason: string;
  status: ExceptionStatus;
  resolutionNote?: string;
  createdAt: string;
  resolvedAt?: string | null;
}

export interface AccountingExceptionListResponse {
  items: AccountingException[];
}

export interface ResolveExceptionRequest {
  action: ExceptionAction;
  note?: string;
}
