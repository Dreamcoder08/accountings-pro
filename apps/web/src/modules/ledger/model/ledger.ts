export interface LedgerLine {
  accountCode: string;
  description?: string;
  debitCents: number;
  creditCents: number;
}

export interface ValidateLedgerRequest {
  reference: string;
  currency: string;
  lines: LedgerLine[];
}

export interface LedgerValidationResult {
  balanced: boolean;
  totalDebitCents: number;
  totalCreditCents: number;
  differenceCents: number;
  engine: string;
  errors: string[];
}

export interface JournalEntry {
  id: string;
  reference: string;
  currency: string;
  lines: LedgerLine[];
  totalDebitCents: number;
  totalCreditCents: number;
  engine: string;
  postedAt: string;
}

export interface JournalEntryListResponse {
  items: JournalEntry[];
}

export interface TrialBalanceRow {
  accountCode: string;
  accountName: string;
  debitCents: number;
  creditCents: number;
  netBalanceCents: number;
}

export interface LedgerSummaryResponse {
  entryCount: number;
  balancedCount: number;
  totalDebitCents: number;
  totalCreditCents: number;
  activeAccountCount: number;
  engine: string;
  accounts: TrialBalanceRow[];
}

export interface EditableLedgerLine {
  id: string;
  accountCode: string;
  description: string;
  debitInput: string;
  creditInput: string;
}
