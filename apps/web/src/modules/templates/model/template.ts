export const TEMPLATE_CATEGORIES = {
  BALANCE: "balance",
  CASHFLOW: "cashflow",
  TAX: "tax",
  PAYROLL: "payroll",
  AUDIT: "audit",
} as const;

export type TemplateCategory =
  (typeof TEMPLATE_CATEGORIES)[keyof typeof TEMPLATE_CATEGORIES];

export const TEMPLATE_CATEGORY_LIST: readonly TemplateCategory[] = [
  TEMPLATE_CATEGORIES.BALANCE,
  TEMPLATE_CATEGORIES.CASHFLOW,
  TEMPLATE_CATEGORIES.TAX,
  TEMPLATE_CATEGORIES.PAYROLL,
  TEMPLATE_CATEGORIES.AUDIT,
];

export const TEMPLATE_CATEGORY_LABELS: Record<TemplateCategory, string> = {
  [TEMPLATE_CATEGORIES.BALANCE]: "Balance Sheet",
  [TEMPLATE_CATEGORIES.CASHFLOW]: "Cashflow",
  [TEMPLATE_CATEGORIES.TAX]: "Tax Compliance",
  [TEMPLATE_CATEGORIES.PAYROLL]: "Payroll",
  [TEMPLATE_CATEGORIES.AUDIT]: "Audit & Controls",
};

export const PLAN_TIERS = {
  BASIC: "basic",
  PRO: "pro",
  PREMIUM: "premium",
} as const;

export type PlanTier = (typeof PLAN_TIERS)[keyof typeof PLAN_TIERS];

export const PLAN_TIER_LIST: readonly PlanTier[] = [
  PLAN_TIERS.BASIC,
  PLAN_TIERS.PRO,
  PLAN_TIERS.PREMIUM,
];

export const TEMPLATE_FORMATS = {
  XLSX: "xlsx",
  CSV: "csv",
  PDF: "pdf",
  JSON: "json",
} as const;

export type TemplateFormat =
  (typeof TEMPLATE_FORMATS)[keyof typeof TEMPLATE_FORMATS];

export interface Template {
  id: string;
  title: string;
  description: string;
  category: TemplateCategory;
  tier: PlanTier;
  format: string;
  createdAt: string;
}

export interface TemplateListResponse {
  items: Template[];
}

export interface CreateTemplateRequest {
  title: string;
  description: string;
  category: TemplateCategory;
  tier: PlanTier;
  format: string;
}

export type UpdateTemplateRequest = CreateTemplateRequest;
