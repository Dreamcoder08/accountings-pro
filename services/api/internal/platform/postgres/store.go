package postgres

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/accountings-pro/api/db/migrations"
	exceptionsmem "github.com/accountings-pro/api/internal/exceptions/adapters/memory"
	exceptionsdomain "github.com/accountings-pro/api/internal/exceptions/domain"
	ledgermem "github.com/accountings-pro/api/internal/ledger/adapters/memory"
	ledgerdomain "github.com/accountings-pro/api/internal/ledger/domain"
	templatesmem "github.com/accountings-pro/api/internal/templates/adapters/memory"
	templatesdomain "github.com/accountings-pro/api/internal/templates/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store bundles Postgres-backed repositories implementing all application persistence ports.
type Store struct {
	pool *pgxpool.Pool
}

func NewStore(ctx context.Context, databaseURL string) (*Store, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect postgres pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	store := &Store{pool: pool}
	if err := store.Bootstrap(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return store, nil
}

func NewStoreFromPool(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Close() {
	if s.pool != nil {
		s.pool.Close()
	}
}

// Bootstrap executes idempotent SQL migrations and seeds empty tables on first boot.
func (s *Store) Bootstrap(ctx context.Context) error {
	entries, err := fs.ReadDir(migrations.Files, ".")
	if err != nil {
		return fmt.Errorf("read embedded migrations: %w", err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	slices.Sort(names)

	for _, name := range names {
		raw, err := fs.ReadFile(migrations.Files, name)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}
		if _, err := s.pool.Exec(ctx, string(raw)); err != nil {
			return fmt.Errorf("apply migration %s: %w", name, err)
		}
	}

	return s.seedIfEmpty(ctx)
}

func (s *Store) seedIfEmpty(ctx context.Context) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin seed tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if empty, err := isTableEmpty(ctx, tx, "accounting_templates"); err != nil {
		return err
	} else if empty {
		for _, tpl := range templatesmem.DefaultSeedTemplates() {
			if _, err := tx.Exec(ctx, `
				INSERT INTO accounting_templates (id, title, description, category, tier, format, created_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7)
				ON CONFLICT (id) DO NOTHING
			`, tpl.ID, tpl.Title, tpl.Description, string(tpl.Category), string(tpl.Tier), tpl.Format, tpl.CreatedAt); err != nil {
				return fmt.Errorf("seed template %s: %w", tpl.ID, err)
			}
		}
	}

	if empty, err := isTableEmpty(ctx, tx, "accounting_periods"); err != nil {
		return err
	} else if empty {
		for _, p := range ledgermem.DefaultSeedPeriods() {
			if _, err := tx.Exec(ctx, `
				INSERT INTO accounting_periods (period, status, closed_at, updated_at)
				VALUES ($1, $2, $3, $4)
				ON CONFLICT (period) DO NOTHING
			`, p.Period, string(p.Status), p.ClosedAt, p.UpdatedAt); err != nil {
				return fmt.Errorf("seed period %s: %w", p.Period, err)
			}
		}
	}

	if empty, err := isTableEmpty(ctx, tx, "journal_entries"); err != nil {
		return err
	} else if empty {
		for _, entry := range ledgermem.DefaultSeedEntries() {
			if err := insertEntryTx(ctx, tx, entry); err != nil {
				return fmt.Errorf("seed entry %s: %w", entry.ID, err)
			}
		}
	}

	if empty, err := isTableEmpty(ctx, tx, "accounting_exceptions"); err != nil {
		return err
	} else if empty {
		for _, ex := range exceptionsmem.DefaultSeedExceptions() {
			if _, err := tx.Exec(ctx, `
				INSERT INTO accounting_exceptions (
					id, entry_id, entry_reference, rule_code, severity, confidence,
					amount_cents, currency, title, reason, status, resolution_note, created_at, resolved_at
				) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
				ON CONFLICT (id) DO NOTHING
			`, ex.ID, ex.EntryID, ex.EntryReference, string(ex.RuleCode), string(ex.Severity),
				ex.Confidence, ex.AmountCents, ex.Currency, ex.Title, ex.Reason,
				string(ex.Status), ex.ResolutionNote, ex.CreatedAt, ex.ResolvedAt); err != nil {
				return fmt.Errorf("seed exception %s: %w", ex.ID, err)
			}
		}
	}

	return tx.Commit(ctx)
}

func isTableEmpty(ctx context.Context, tx pgx.Tx, table string) (bool, error) {
	var count int
	if err := tx.QueryRow(ctx, "SELECT COUNT(*) FROM "+table).Scan(&count); err != nil {
		return false, fmt.Errorf("count %s: %w", table, err)
	}
	return count == 0, nil
}

// --- Templates Repository ---

type TemplateStore struct{ pool *pgxpool.Pool }

func (s *Store) Templates() *TemplateStore { return &TemplateStore{pool: s.pool} }

func (r *TemplateStore) List(ctx context.Context, category templatesdomain.Category) ([]templatesdomain.Template, error) {
	var rows pgx.Rows
	var err error
	if category == "" {
		rows, err = r.pool.Query(ctx, `
			SELECT id, title, description, category, tier, format, created_at
			FROM accounting_templates
			ORDER BY created_at DESC
		`)
	} else {
		rows, err = r.pool.Query(ctx, `
			SELECT id, title, description, category, tier, format, created_at
			FROM accounting_templates
			WHERE category = $1
			ORDER BY created_at DESC
		`, string(category))
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []templatesdomain.Template
	for rows.Next() {
		var tpl templatesdomain.Template
		var cat, tier string
		if err := rows.Scan(&tpl.ID, &tpl.Title, &tpl.Description, &cat, &tier, &tpl.Format, &tpl.CreatedAt); err != nil {
			return nil, err
		}
		tpl.Category = templatesdomain.Category(cat)
		tpl.Tier = templatesdomain.PlanTier(tier)
		tpl.CreatedAt = tpl.CreatedAt.UTC()
		out = append(out, tpl)
	}
	return out, rows.Err()
}

func (r *TemplateStore) GetByID(ctx context.Context, id string) (templatesdomain.Template, error) {
	var tpl templatesdomain.Template
	var cat, tier string
	err := r.pool.QueryRow(ctx, `
		SELECT id, title, description, category, tier, format, created_at
		FROM accounting_templates
		WHERE id = $1
	`, id).Scan(&tpl.ID, &tpl.Title, &tpl.Description, &cat, &tier, &tpl.Format, &tpl.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return templatesdomain.Template{}, templatesdomain.ErrNotFound
		}
		return templatesdomain.Template{}, err
	}
	tpl.Category = templatesdomain.Category(cat)
	tpl.Tier = templatesdomain.PlanTier(tier)
	tpl.CreatedAt = tpl.CreatedAt.UTC()
	return tpl, nil
}

func (r *TemplateStore) Save(ctx context.Context, tpl templatesdomain.Template) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO accounting_templates (id, title, description, category, tier, format, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, tpl.ID, tpl.Title, tpl.Description, string(tpl.Category), string(tpl.Tier), tpl.Format, tpl.CreatedAt)
	return err
}

func (r *TemplateStore) Update(ctx context.Context, tpl templatesdomain.Template) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE accounting_templates
		SET title = $2, description = $3, category = $4, tier = $5, format = $6
		WHERE id = $1
	`, tpl.ID, tpl.Title, tpl.Description, string(tpl.Category), string(tpl.Tier), tpl.Format)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return templatesdomain.ErrNotFound
	}
	return nil
}

func (r *TemplateStore) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM accounting_templates WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return templatesdomain.ErrNotFound
	}
	return nil
}

// --- Ledger Entry & Period Repositories ---

type LedgerStore struct{ pool *pgxpool.Pool }

func (s *Store) Ledger() *LedgerStore { return &LedgerStore{pool: s.pool} }

func (r *LedgerStore) List(ctx context.Context) ([]ledgerdomain.PostedEntry, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, reference, currency, period, status, reversal_of_entry_id, reversed_by_entry_id,
		       total_debit_cents, total_credit_cents, engine, source_type, source_ref, confidence,
		       provenance_reasoning, posted_at
		FROM journal_entries
		ORDER BY posted_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := make([]ledgerdomain.PostedEntry, 0)
	byID := make(map[string]int)
	for rows.Next() {
		entry, err := scanEntry(rows)
		if err != nil {
			return nil, err
		}
		byID[entry.ID] = len(entries)
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return entries, nil
	}

	lineRows, err := r.pool.Query(ctx, `
		SELECT entry_id, account_code, description, debit_cents, credit_cents
		FROM journal_lines
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer lineRows.Close()

	for lineRows.Next() {
		var entryID string
		var line ledgerdomain.LedgerLine
		if err := lineRows.Scan(&entryID, &line.AccountCode, &line.Description, &line.DebitCents, &line.CreditCents); err != nil {
			return nil, err
		}
		if idx, ok := byID[entryID]; ok {
			entries[idx].Lines = append(entries[idx].Lines, line)
		}
	}
	return entries, lineRows.Err()
}

func (r *LedgerStore) GetByID(ctx context.Context, id string) (ledgerdomain.PostedEntry, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, reference, currency, period, status, reversal_of_entry_id, reversed_by_entry_id,
		       total_debit_cents, total_credit_cents, engine, source_type, source_ref, confidence,
		       provenance_reasoning, posted_at
		FROM journal_entries
		WHERE id = $1
	`, id)
	entry, err := scanEntry(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ledgerdomain.PostedEntry{}, ledgerdomain.ErrEntryNotFound
		}
		return ledgerdomain.PostedEntry{}, err
	}

	lineRows, err := r.pool.Query(ctx, `
		SELECT account_code, description, debit_cents, credit_cents
		FROM journal_lines
		WHERE entry_id = $1
		ORDER BY id ASC
	`, id)
	if err != nil {
		return ledgerdomain.PostedEntry{}, err
	}
	defer lineRows.Close()

	for lineRows.Next() {
		var line ledgerdomain.LedgerLine
		if err := lineRows.Scan(&line.AccountCode, &line.Description, &line.DebitCents, &line.CreditCents); err != nil {
			return ledgerdomain.PostedEntry{}, err
		}
		entry.Lines = append(entry.Lines, line)
	}
	return entry, lineRows.Err()
}

func (r *LedgerStore) Save(ctx context.Context, entry ledgerdomain.PostedEntry) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := insertEntryTx(ctx, tx, entry); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func insertEntryTx(ctx context.Context, tx pgx.Tx, entry ledgerdomain.PostedEntry) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO journal_entries (
			id, reference, currency, period, status, reversal_of_entry_id, reversed_by_entry_id,
			total_debit_cents, total_credit_cents, engine, source_type, source_ref, confidence,
			provenance_reasoning, posted_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
	`, entry.ID, entry.Reference, entry.Currency, entry.Period, string(entry.Status),
		entry.ReversalOfEntryID, entry.ReversedByEntryID,
		entry.TotalDebitCents, entry.TotalCreditCents, entry.Engine,
		string(entry.Provenance.SourceType), entry.Provenance.SourceRef,
		entry.Provenance.Confidence, entry.Provenance.Reasoning, entry.PostedAt)
	if err != nil {
		return err
	}

	for _, line := range entry.Lines {
		if _, err := tx.Exec(ctx, `
			INSERT INTO journal_lines (entry_id, account_code, description, debit_cents, credit_cents)
			VALUES ($1, $2, $3, $4, $5)
		`, entry.ID, line.AccountCode, line.Description, line.DebitCents, line.CreditCents); err != nil {
			return err
		}
	}
	return nil
}

func (r *LedgerStore) MarkReversed(ctx context.Context, id string, reversedByID string) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE journal_entries
		SET status = 'reversed', reversed_by_entry_id = $2
		WHERE id = $1 AND status = 'posted'
	`, id, reversedByID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() > 0 {
		return nil
	}

	var status string
	err = r.pool.QueryRow(ctx, `SELECT status FROM journal_entries WHERE id = $1`, id).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ledgerdomain.ErrEntryNotFound
	}
	if err != nil {
		return err
	}
	if status == string(ledgerdomain.EntryStatusReversed) {
		return ledgerdomain.ErrEntryAlreadyReversed
	}
	return nil
}

func (r *LedgerStore) ListPeriods(ctx context.Context) ([]ledgerdomain.AccountingPeriod, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT period, status, closed_at, updated_at
		FROM accounting_periods
		ORDER BY period DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ledgerdomain.AccountingPeriod
	for rows.Next() {
		var p ledgerdomain.AccountingPeriod
		var status string
		if err := rows.Scan(&p.Period, &status, &p.ClosedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		p.Status = ledgerdomain.PeriodStatus(status)
		p.UpdatedAt = p.UpdatedAt.UTC()
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *LedgerStore) GetPeriod(ctx context.Context, period string) (ledgerdomain.AccountingPeriod, error) {
	var p ledgerdomain.AccountingPeriod
	var status string
	err := r.pool.QueryRow(ctx, `
		SELECT period, status, closed_at, updated_at
		FROM accounting_periods
		WHERE period = $1
	`, period).Scan(&p.Period, &status, &p.ClosedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ledgerdomain.AccountingPeriod{}, ledgerdomain.ErrPeriodNotFound
		}
		return ledgerdomain.AccountingPeriod{}, err
	}
	p.Status = ledgerdomain.PeriodStatus(status)
	p.UpdatedAt = p.UpdatedAt.UTC()
	return p, nil
}

func (r *LedgerStore) UpsertPeriod(ctx context.Context, period ledgerdomain.AccountingPeriod) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO accounting_periods (period, status, closed_at, updated_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (period) DO UPDATE
		SET status = EXCLUDED.status,
		    closed_at = EXCLUDED.closed_at,
		    updated_at = EXCLUDED.updated_at
	`, period.Period, string(period.Status), period.ClosedAt, period.UpdatedAt)
	return err
}

func scanEntry(scanner interface{ Scan(...any) error }) (ledgerdomain.PostedEntry, error) {
	var entry ledgerdomain.PostedEntry
	var status, sourceType string
	err := scanner.Scan(
		&entry.ID,
		&entry.Reference,
		&entry.Currency,
		&entry.Period,
		&status,
		&entry.ReversalOfEntryID,
		&entry.ReversedByEntryID,
		&entry.TotalDebitCents,
		&entry.TotalCreditCents,
		&entry.Engine,
		&sourceType,
		&entry.Provenance.SourceRef,
		&entry.Provenance.Confidence,
		&entry.Provenance.Reasoning,
		&entry.PostedAt,
	)
	if err != nil {
		return ledgerdomain.PostedEntry{}, err
	}
	entry.Currency = strings.TrimSpace(entry.Currency)
	entry.Period = strings.TrimSpace(entry.Period)
	entry.Status = ledgerdomain.EntryStatus(status)
	entry.Provenance.SourceType = ledgerdomain.SourceType(sourceType)
	entry.PostedAt = entry.PostedAt.UTC()
	entry.Lines = make([]ledgerdomain.LedgerLine, 0)
	return entry, nil
}

// --- Exceptions Repository ---

type ExceptionStore struct{ pool *pgxpool.Pool }

func (s *Store) Exceptions() *ExceptionStore { return &ExceptionStore{pool: s.pool} }

func (r *ExceptionStore) List(ctx context.Context, statusFilter string) ([]exceptionsdomain.AccountingException, error) {
	query := `
		SELECT id, entry_id, entry_reference, rule_code, severity, confidence,
		       amount_cents, currency, title, reason, status, resolution_note, created_at, resolved_at
		FROM accounting_exceptions
	`
	var args []any
	switch statusFilter {
	case "", "all":
	case "resolved":
		query += " WHERE status IN ('approved', 'dismissed')"
	default:
		query += " WHERE status = $1"
		args = append(args, statusFilter)
	}
	query += " ORDER BY created_at DESC"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]exceptionsdomain.AccountingException, 0)
	for rows.Next() {
		ex, err := scanException(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, ex)
	}
	return out, rows.Err()
}

func (r *ExceptionStore) GetByID(ctx context.Context, id string) (exceptionsdomain.AccountingException, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, entry_id, entry_reference, rule_code, severity, confidence,
		       amount_cents, currency, title, reason, status, resolution_note, created_at, resolved_at
		FROM accounting_exceptions
		WHERE id = $1
	`, id)
	ex, err := scanException(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return exceptionsdomain.AccountingException{}, exceptionsdomain.ErrExceptionNotFound
		}
		return exceptionsdomain.AccountingException{}, err
	}
	return ex, nil
}

func (r *ExceptionStore) Save(ctx context.Context, ex exceptionsdomain.AccountingException) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO accounting_exceptions (
			id, entry_id, entry_reference, rule_code, severity, confidence,
			amount_cents, currency, title, reason, status, resolution_note, created_at, resolved_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
	`, ex.ID, ex.EntryID, ex.EntryReference, string(ex.RuleCode), string(ex.Severity),
		ex.Confidence, ex.AmountCents, ex.Currency, ex.Title, ex.Reason,
		string(ex.Status), ex.ResolutionNote, ex.CreatedAt, ex.ResolvedAt)
	return err
}

func (r *ExceptionStore) Update(ctx context.Context, ex exceptionsdomain.AccountingException) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE accounting_exceptions
		SET status = $2, resolution_note = $3, resolved_at = $4
		WHERE id = $1
	`, ex.ID, string(ex.Status), ex.ResolutionNote, ex.ResolvedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return exceptionsdomain.ErrExceptionNotFound
	}
	return nil
}

func scanException(scanner interface{ Scan(...any) error }) (exceptionsdomain.AccountingException, error) {
	var ex exceptionsdomain.AccountingException
	var ruleCode, severity, status string
	err := scanner.Scan(
		&ex.ID,
		&ex.EntryID,
		&ex.EntryReference,
		&ruleCode,
		&severity,
		&ex.Confidence,
		&ex.AmountCents,
		&ex.Currency,
		&ex.Title,
		&ex.Reason,
		&status,
		&ex.ResolutionNote,
		&ex.CreatedAt,
		&ex.ResolvedAt,
	)
	if err != nil {
		return exceptionsdomain.AccountingException{}, err
	}
	ex.Currency = strings.TrimSpace(ex.Currency)
	ex.RuleCode = exceptionsdomain.RuleCode(ruleCode)
	ex.Severity = exceptionsdomain.Severity(severity)
	ex.Status = exceptionsdomain.ExceptionStatus(status)
	ex.CreatedAt = ex.CreatedAt.UTC()
	return ex, nil
}
