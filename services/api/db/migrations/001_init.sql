CREATE TABLE IF NOT EXISTS accounting_templates (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    category TEXT NOT NULL CHECK (category IN ('balance', 'cashflow', 'tax', 'payroll', 'audit')),
    tier TEXT NOT NULL CHECK (tier IN ('basic', 'pro', 'premium')),
    format TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_accounting_templates_category
    ON accounting_templates (category);

CREATE TABLE IF NOT EXISTS journal_entries (
    id TEXT PRIMARY KEY,
    reference TEXT NOT NULL,
    currency CHAR(3) NOT NULL,
    total_debit_cents BIGINT NOT NULL CHECK (total_debit_cents > 0),
    total_credit_cents BIGINT NOT NULL CHECK (total_credit_cents > 0 AND total_credit_cents = total_debit_cents),
    engine TEXT NOT NULL,
    posted_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_journal_entries_posted_at
    ON journal_entries (posted_at DESC);

CREATE TABLE IF NOT EXISTS journal_lines (
    id BIGSERIAL PRIMARY KEY,
    entry_id TEXT NOT NULL REFERENCES journal_entries(id) ON DELETE CASCADE,
    account_code TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    debit_cents BIGINT NOT NULL DEFAULT 0 CHECK (debit_cents >= 0),
    credit_cents BIGINT NOT NULL DEFAULT 0 CHECK (credit_cents >= 0),
    CHECK ((debit_cents > 0 AND credit_cents = 0) OR (credit_cents > 0 AND debit_cents = 0))
);

CREATE INDEX IF NOT EXISTS idx_journal_lines_entry_id
    ON journal_lines (entry_id);

CREATE INDEX IF NOT EXISTS idx_journal_lines_account_code
    ON journal_lines (account_code);
