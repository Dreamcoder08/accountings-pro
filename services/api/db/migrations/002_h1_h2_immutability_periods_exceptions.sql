-- Horizonte 1 & 2: Ledger Immutability, Accounting Periods, Provenance, and Exception Queue

CREATE TABLE IF NOT EXISTS accounting_periods (
    period CHAR(7) PRIMARY KEY CHECK (period ~ '^[0-9]{4}-[0-9]{2}$'),
    status TEXT NOT NULL CHECK (status IN ('open', 'closed')),
    closed_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE journal_entries
    ADD COLUMN IF NOT EXISTS period CHAR(7) NOT NULL DEFAULT '2026-12',
    ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'posted' CHECK (status IN ('posted', 'reversed')),
    ADD COLUMN IF NOT EXISTS reversal_of_entry_id TEXT REFERENCES journal_entries(id),
    ADD COLUMN IF NOT EXISTS reversed_by_entry_id TEXT REFERENCES journal_entries(id),
    ADD COLUMN IF NOT EXISTS source_type TEXT NOT NULL DEFAULT 'manual' CHECK (source_type IN ('manual', 'copilot', 'document', 'reversal')),
    ADD COLUMN IF NOT EXISTS source_ref TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS confidence DOUBLE PRECISION NOT NULL DEFAULT 1.0 CHECK (confidence >= 0.0 AND confidence <= 1.0),
    ADD COLUMN IF NOT EXISTS provenance_reasoning TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_journal_entries_period
    ON journal_entries (period);

CREATE INDEX IF NOT EXISTS idx_journal_entries_status
    ON journal_entries (status);

CREATE TABLE IF NOT EXISTS accounting_exceptions (
    id TEXT PRIMARY KEY,
    entry_id TEXT NOT NULL REFERENCES journal_entries(id),
    entry_reference TEXT NOT NULL,
    rule_code TEXT NOT NULL CHECK (rule_code IN ('low_confidence', 'high_value', 'duplicate_suspected', 'unusual_account')),
    severity TEXT NOT NULL CHECK (severity IN ('low', 'medium', 'high')),
    confidence DOUBLE PRECISION NOT NULL CHECK (confidence >= 0.0 AND confidence <= 1.0),
    amount_cents BIGINT NOT NULL CHECK (amount_cents > 0),
    currency CHAR(3) NOT NULL,
    title TEXT NOT NULL,
    reason TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'approved', 'dismissed')),
    resolution_note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_accounting_exceptions_status
    ON accounting_exceptions (status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_accounting_exceptions_entry_id
    ON accounting_exceptions (entry_id);
