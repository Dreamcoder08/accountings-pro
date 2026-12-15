package ruleengine

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/accountings-pro/api/internal/copilot/domain"
	ledgerdomain "github.com/accountings-pro/api/internal/ledger/domain"
	tpldomain "github.com/accountings-pro/api/internal/templates/domain"
)

const EngineName = "accountings-copilot-v1"

// LedgerReader is the narrow interface the rule engine needs from the ledger module.
type LedgerReader interface {
	GetLedgerSummary(ctx context.Context) (ledgerdomain.LedgerSummary, error)
	ValidateJournalEntry(ctx context.Context, entry ledgerdomain.JournalEntry) (ledgerdomain.ValidationResult, error)
}

// TemplateReader is the narrow read-only interface the rule engine needs from the templates module.
type TemplateReader interface {
	ListTemplates(ctx context.Context, category tpldomain.Category) ([]tpldomain.Template, error)
}

// IDGenerator abstracts response ID generation for deterministic tests.
type IDGenerator interface {
	NewID() string
}

type Engine struct {
	ledger    LedgerReader
	templates TemplateReader
	ids       IDGenerator
	clock     func() time.Time
}

func NewEngine(ledger LedgerReader, templates TemplateReader, ids IDGenerator, clock func() time.Time) *Engine {
	if clock == nil {
		clock = time.Now
	}
	return &Engine{
		ledger:    ledger,
		templates: templates,
		ids:       ids,
		clock:     clock,
	}
}

var amountPattern = regexp.MustCompile(`(?:\$|€|S/\s*)?(\d{1,3}(?:,\d{3})+(?:\.\d{1,2})?|\d+(?:\.\d{1,2})?)`)

func (e *Engine) Assist(ctx context.Context, prompt string) (domain.AssistResponse, error) {
	lower := strings.ToLower(prompt)
	now := e.clock().UTC()
	id := e.ids.NewID()

	switch detectIntent(lower) {
	case domain.IntentRecommendTemplates:
		return e.handleRecommendTemplates(ctx, id, now, lower)
	case domain.IntentAnalyzeLedger:
		return e.handleAnalyzeLedger(ctx, id, now)
	case domain.IntentDraftEntry:
		return e.handleDraftEntry(ctx, id, now, lower)
	default:
		return e.handleGeneral(ctx, id, now)
	}
}

func detectIntent(lower string) domain.Intent {
	// Check explicit template requests first.
	if hasAny(lower,
		"template", "templates", "plantilla", "plantillas",
		"workbook", "spreadsheet", "excel", "xlsx", "workpaper",
		"recommend", "recomienda", "recomendación", "recomendacion",
	) {
		return domain.IntentRecommendTemplates
	}

	// Check explicit ledger/trial-balance analysis requests.
	if hasAny(lower,
		"trial balance", "balance de comprobación", "balance de comprobacion",
		"ledger summary", "summary", "resumen", "kpi", "kpis",
		"status", "estado", "analyze", "analiza", "análisis", "analisis",
		"posted entries", "asientos", "how are my books", "salud financiera",
		"total debit", "total credit", "cuentas activas",
	) && !hasAny(lower, "draft", "create entry", "record", "post", "registrar", "contabilizar", "nuevo asiento") {
		return domain.IntentAnalyzeLedger
	}

	// Check journal entry drafting intents (EN + ES).
	if hasAny(lower,
		"payroll", "nómina", "nomina", "sueldos", "salarios", "planilla", "salary", "salaries",
		"invoice", "factura", "revenue", "ingreso", "ingresos", "venta", "ventas", "consulting", "consultoría", "consultoria", "saas", "subscription", "suscripción", "suscripcion", "cobro",
		"cloud", "aws", "gcp", "azure", "server", "servidor", "software", "gasto", "gastos", "expense", "expenses", "rent", "alquiler", "hosting", "bill", "pago", "vendor", "proveedor",
		"tax", "impuesto", "impuestos", "iva", "igv", "vat", "withholding", "retención", "retencion",
		"draft", "journal entry", "asiento", "record", "registrar", "contabilizar", "book ",
	) {
		return domain.IntentDraftEntry
	}

	// Category-only prompts such as "cashflow" or "audit" map naturally to templates.
	if hasAny(lower, "cashflow", "cash flow", "flujo de caja", "flujo", "audit", "auditoría", "auditoria", "balance sheet") {
		return domain.IntentRecommendTemplates
	}

	return domain.IntentGeneral
}

func (e *Engine) handleDraftEntry(ctx context.Context, id string, now time.Time, lower string) (domain.AssistResponse, error) {
	currency := parseCurrency(lower)
	amountCents, parsedAmount := parseAmountCents(lower)
	if amountCents <= 0 {
		amountCents = 250000 // Default $2,500.00 when no amount is supplied
	}

	refSuffix := now.Format("0102-1504")
	var draft ledgerdomain.JournalEntry
	var summary string
	var reasoning []string
	var followUps []string

	switch {
	case hasAny(lower, "payroll", "nómina", "nomina", "sueldos", "salarios", "planilla", "salary", "salaries"):
		taxCents := amountCents * 20 / 100
		netCents := amountCents - taxCents
		draft = ledgerdomain.JournalEntry{
			Reference: "JE-PAY-" + refSuffix,
			Currency:  currency,
			Period:    ledgerdomain.DefaultPeriod,
			Lines: []ledgerdomain.LedgerLine{
				{
					AccountCode: "5101",
					Description: "Gross payroll expense accrual",
					DebitCents:  amountCents,
					CreditCents: 0,
				},
				{
					AccountCode: "2201",
					Description: "Net salaries payable to employees (80%)",
					DebitCents:  0,
					CreditCents: netCents,
				},
				{
					AccountCode: "2301",
					Description: "Payroll tax withholdings payable (20%)",
					DebitCents:  0,
					CreditCents: taxCents,
				},
			},
		}
		summary = fmt.Sprintf(
			"Drafted a balanced payroll accrual entry for %s (%s) splitting 80%% to Payroll Liabilities and 20%% to Tax Payable.",
			formatMoney(amountCents, currency), currency,
		)
		reasoning = []string{
			"Debits 5101 Payroll Expense for the full gross payroll obligation.",
			"Credits 2201 Payroll Liabilities (80%) for net employee take-home pay.",
			"Credits 2301 Tax Payable (20%) for statutory payroll withholdings.",
			"Verified exact cent-level balance so total debits equal total credits.",
		}
		followUps = []string{
			"Recommend payroll accounting templates",
			"Analyze current trial balance summary",
			"Draft a tax remittance entry for $1,200 USD",
		}

	case hasAny(lower, "invoice", "factura", "revenue", "ingreso", "ingresos", "venta", "ventas", "consulting", "consultoría", "consultoria", "saas", "subscription", "suscripción", "suscripcion", "cobro"):
		debitCode := "1101"
		debitDesc := "Cash receipt from customer"
		if hasAny(lower, "invoice", "factura", "receivable", "crédito", "credito") {
			debitCode = "1201"
			debitDesc = "Customer invoice receivable"
		}
		creditCode := "4101"
		creditDesc := "Consulting services revenue"
		if hasAny(lower, "saas", "subscription", "suscripción", "suscripcion") {
			creditCode = "4102"
			creditDesc = "SaaS subscription revenue"
		}
		draft = ledgerdomain.JournalEntry{
			Reference: "JE-REV-" + refSuffix,
			Currency:  currency,
			Period:    ledgerdomain.DefaultPeriod,
			Lines: []ledgerdomain.LedgerLine{
				{
					AccountCode: debitCode,
					Description: debitDesc,
					DebitCents:  amountCents,
					CreditCents: 0,
				},
				{
					AccountCode: creditCode,
					Description: creditDesc,
					DebitCents:  0,
					CreditCents: amountCents,
				},
			},
		}
		summary = fmt.Sprintf(
			"Drafted a balanced revenue recognition entry for %s using %s and %s.",
			formatMoney(amountCents, currency),
			debitCode+" "+ledgerdomain.AccountName(debitCode),
			creditCode+" "+ledgerdomain.AccountName(creditCode),
		)
		reasoning = []string{
			fmt.Sprintf("Debits %s (%s) to increase assets for the billed amount.", debitCode, ledgerdomain.AccountName(debitCode)),
			fmt.Sprintf("Credits %s (%s) to recognize earned revenue under accrual accounting.", creditCode, ledgerdomain.AccountName(creditCode)),
		}
		followUps = []string{
			"Show my trial balance summary",
			"Draft a cloud infrastructure bill for $1,850 USD",
			"Recommend cashflow forecast templates",
		}

	case hasAny(lower, "tax", "impuesto", "impuestos", "iva", "igv", "vat", "withholding", "retención", "retencion"):
		draft = ledgerdomain.JournalEntry{
			Reference: "JE-TAX-" + refSuffix,
			Currency:  currency,
			Period:    ledgerdomain.DefaultPeriod,
			Lines: []ledgerdomain.LedgerLine{
				{
					AccountCode: "2301",
					Description: "Settlement of accrued VAT / tax liability",
					DebitCents:  amountCents,
					CreditCents: 0,
				},
				{
					AccountCode: "1101",
					Description: "Bank disbursement to tax authority",
					DebitCents:  0,
					CreditCents: amountCents,
				},
			},
		}
		summary = fmt.Sprintf(
			"Drafted a balanced tax remittance journal entry for %s clearing Tax Payable against Cash & Equivalents.",
			formatMoney(amountCents, currency),
		)
		reasoning = []string{
			"Debits 2301 Tax Payable to reduce outstanding tax liabilities.",
			"Credits 1101 Cash & Equivalents to record the outgoing payment.",
		}
		followUps = []string{
			"Recommend tax reconciliation templates",
			"Analyze current trial balance",
			"Draft a monthly payroll accrual for $6,400 USD",
		}

	case hasAny(lower, "cloud", "aws", "gcp", "azure", "server", "servidor", "hosting"):
		creditCode := "2101"
		creditDesc := "Cloud vendor invoice payable"
		if hasAny(lower, "paid", "pagado", "cash", "efectivo") {
			creditCode = "1101"
			creditDesc = "Direct bank payment for cloud hosting"
		}
		draft = ledgerdomain.JournalEntry{
			Reference: "JE-CLD-" + refSuffix,
			Currency:  currency,
			Period:    ledgerdomain.DefaultPeriod,
			Lines: []ledgerdomain.LedgerLine{
				{
					AccountCode: "5201",
					Description: "Cloud infrastructure & compute usage",
					DebitCents:  amountCents,
					CreditCents: 0,
				},
				{
					AccountCode: creditCode,
					Description: creditDesc,
					DebitCents:  0,
					CreditCents: amountCents,
				},
			},
		}
		summary = fmt.Sprintf(
			"Drafted a balanced cloud infrastructure expense entry for %s.",
			formatMoney(amountCents, currency),
		)
		reasoning = []string{
			"Debits 5201 Cloud Infrastructure to recognize hosting and compute cost.",
			fmt.Sprintf("Credits %s (%s) to record the corresponding liability or cash outflow.", creditCode, ledgerdomain.AccountName(creditCode)),
		}
		followUps = []string{
			"Analyze current trial balance",
			"Draft a consulting revenue invoice for $4,500 USD",
			"Recommend audit workpaper templates",
		}

	default:
		creditCode := "2101"
		creditDesc := "Vendor invoice payable"
		if hasAny(lower, "paid", "pagado", "cash", "efectivo") {
			creditCode = "1101"
			creditDesc = "Cash disbursement for operating expense"
		}
		draft = ledgerdomain.JournalEntry{
			Reference: "JE-OPX-" + refSuffix,
			Currency:  currency,
			Period:    ledgerdomain.DefaultPeriod,
			Lines: []ledgerdomain.LedgerLine{
				{
					AccountCode: "5301",
					Description: "General operating expense",
					DebitCents:  amountCents,
					CreditCents: 0,
				},
				{
					AccountCode: creditCode,
					Description: creditDesc,
					DebitCents:  0,
					CreditCents: amountCents,
				},
			},
		}
		summary = fmt.Sprintf(
			"Drafted a balanced operating expense journal entry for %s.",
			formatMoney(amountCents, currency),
		)
		reasoning = []string{
			"Debits 5301 Operating Expenses to recognize the period cost.",
			fmt.Sprintf("Credits %s (%s) to keep the double-entry ledger balanced.", creditCode, ledgerdomain.AccountName(creditCode)),
		}
		followUps = []string{
			"Analyze current trial balance",
			"Draft a payroll entry for $8,000 USD",
			"Recommend balance sheet templates",
		}
	}

	confidence := 0.90
	if !parsedAmount {
		confidence = 0.78
		reasoning = append(reasoning, "No explicit amount was detected in the prompt, so a default of 2,500.00 was used; adjust line amounts before posting.")
	}

	provenance := ledgerdomain.EntryProvenance{
		SourceType: ledgerdomain.SourceCopilot,
		SourceRef:  id,
		Confidence: confidence,
		Reasoning:  summary,
	}
	draft.Provenance = &provenance

	if e.ledger != nil {
		validation, err := e.ledger.ValidateJournalEntry(ctx, draft)
		if err != nil {
			return domain.AssistResponse{}, err
		}
		if !validation.Balanced {
			return domain.AssistResponse{}, ledgerdomain.ValidationError{Errors: validation.Errors}
		}
	}

	return domain.AssistResponse{
		ID:                 id,
		Intent:             domain.IntentDraftEntry,
		Summary:            summary,
		Reasoning:          reasoning,
		Engine:             EngineName,
		Confidence:         confidence,
		Provenance:         provenance,
		DraftEntry:         &draft,
		SuggestedFollowUps: followUps,
		CreatedAt:          now,
	}, nil
}

func (e *Engine) handleRecommendTemplates(ctx context.Context, id string, now time.Time, lower string) (domain.AssistResponse, error) {
	category := detectTemplateCategory(lower)
	templates, err := e.templates.ListTemplates(ctx, category)
	if err != nil {
		return domain.AssistResponse{}, err
	}

	var summary string
	var reasoning []string
	if category != "" {
		summary = fmt.Sprintf("Found %d accounting template(s) matching the %q category from your live library.", len(templates), category)
		reasoning = []string{
			fmt.Sprintf("Detected template category intent: %s.", category),
			"Queried the live templates repository via the templates service.",
		}
	} else {
		summary = fmt.Sprintf("Here are all %d accounting templates currently available in your workspace library.", len(templates))
		reasoning = []string{
			"No single category filter was specified, so the full active catalog is returned.",
			"Templates cover balance sheet, cashflow, tax, payroll, and audit workflows.",
		}
	}

	return domain.AssistResponse{
		ID:                   id,
		Intent:               domain.IntentRecommendTemplates,
		Summary:              summary,
		Reasoning:            reasoning,
		Engine:               EngineName,
		Confidence:           0.95,
		Provenance:           ledgerdomain.EntryProvenance{SourceType: ledgerdomain.SourceCopilot, SourceRef: id, Confidence: 0.95, Reasoning: summary},
		RecommendedTemplates: templates,
		SuggestedFollowUps: []string{
			"Draft a payroll accrual entry for $5,000 USD",
			"Analyze my current trial balance summary",
			"Show tax reconciliation templates",
		},
		CreatedAt: now,
	}, nil
}

func (e *Engine) handleAnalyzeLedger(ctx context.Context, id string, now time.Time) (domain.AssistResponse, error) {
	summaryData, err := e.ledger.GetLedgerSummary(ctx)
	if err != nil {
		return domain.AssistResponse{}, err
	}

	balanceStatus := "fully balanced"
	if summaryData.TotalDebitCents != summaryData.TotalCreditCents {
		balanceStatus = fmt.Sprintf("out of balance by %s", formatMoney(summaryData.TotalDebitCents-summaryData.TotalCreditCents, "USD"))
	}

	summary := fmt.Sprintf(
		"Your ledger currently holds %d posted entries (%d balanced) across %d active accounts, with %s in total debits and %s in total credits (%s).",
		summaryData.EntryCount,
		summaryData.BalancedCount,
		summaryData.ActiveAccountCount,
		formatMoney(summaryData.TotalDebitCents, "USD"),
		formatMoney(summaryData.TotalCreditCents, "USD"),
		balanceStatus,
	)

	reasoning := []string{
		fmt.Sprintf("Validated engine: %s.", summaryData.Engine),
		fmt.Sprintf("Entries balanced ratio: %d/%d.", summaryData.BalancedCount, summaryData.EntryCount),
	}

	if len(summaryData.Accounts) > 0 {
		sorted := slices.Clone(summaryData.Accounts)
		slices.SortFunc(sorted, func(a, b ledgerdomain.TrialBalanceRow) int {
			volA := a.DebitCents + a.CreditCents
			volB := b.DebitCents + b.CreditCents
			if volB > volA {
				return 1
			}
			if volB < volA {
				return -1
			}
			return strings.Compare(a.AccountCode, b.AccountCode)
		})
		limit := min(3, len(sorted))
		topParts := make([]string, 0, limit)
		for _, acct := range sorted[:limit] {
			topParts = append(topParts, fmt.Sprintf("%s %s (net %s)", acct.AccountCode, acct.AccountName, formatMoney(acct.NetBalanceCents, "USD")))
		}
		reasoning = append(reasoning, "Highest-activity accounts: "+strings.Join(topParts, ", ")+".")
	}

	return domain.AssistResponse{
		ID:         id,
		Intent:     domain.IntentAnalyzeLedger,
		Summary:    summary,
		Reasoning:  reasoning,
		Engine:     EngineName,
		Confidence: 0.96,
		Provenance: ledgerdomain.EntryProvenance{SourceType: ledgerdomain.SourceCopilot, SourceRef: id, Confidence: 0.96, Reasoning: summary},
		SuggestedFollowUps: []string{
			"Draft a consulting invoice for $4,500 USD",
			"Draft a cloud infrastructure bill for $1,200 USD",
			"Recommend audit and balance sheet templates",
		},
		CreatedAt: now,
	}, nil
}

func (e *Engine) handleGeneral(ctx context.Context, id string, now time.Time) (domain.AssistResponse, error) {
	summaryData, err := e.ledger.GetLedgerSummary(ctx)
	if err != nil {
		return domain.AssistResponse{}, err
	}
	templates, err := e.templates.ListTemplates(ctx, "")
	if err != nil {
		return domain.AssistResponse{}, err
	}

	summary := fmt.Sprintf(
		"Accountings Pro Copilot is ready. Your workspace currently tracks %d posted journal entries (%s total volume) and %d accounting templates.",
		summaryData.EntryCount,
		formatMoney(summaryData.TotalDebitCents, "USD"),
		len(templates),
	)

	return domain.AssistResponse{
		ID:      id,
		Intent:  domain.IntentGeneral,
		Summary: summary,
		Reasoning: []string{
			"You can ask me to draft balanced double-entry journal entries in English or Spanish.",
			"You can request a real-time trial balance analysis of your posted ledger.",
			"You can ask for template recommendations across balance, cashflow, tax, payroll, and audit categories.",
		},
		Engine:     EngineName,
		Confidence: 0.95,
		Provenance: ledgerdomain.EntryProvenance{SourceType: ledgerdomain.SourceCopilot, SourceRef: id, Confidence: 0.95, Reasoning: summary},
		SuggestedFollowUps: []string{
			"Draft a payroll accrual for $6,500 USD",
			"Analyze my current trial balance summary",
			"Recommend cashflow and tax templates",
		},
		CreatedAt: now,
	}, nil
}

func detectTemplateCategory(lower string) tpldomain.Category {
	switch {
	case hasAny(lower, "payroll", "nómina", "nomina", "sueldos", "planilla"):
		return tpldomain.CategoryPayroll
	case hasAny(lower, "cashflow", "cash flow", "flujo", "liquidez"):
		return tpldomain.CategoryCashflow
	case hasAny(lower, "tax", "impuesto", "iva", "igv", "vat"):
		return tpldomain.CategoryTax
	case hasAny(lower, "audit", "auditoría", "auditoria", "sampling"):
		return tpldomain.CategoryAudit
	case hasAny(lower, "balance", "ifrs", "general balance"):
		return tpldomain.CategoryBalance
	default:
		return ""
	}
}

func parseCurrency(lower string) string {
	switch {
	case strings.Contains(lower, "eur") || strings.Contains(lower, "€"):
		return "EUR"
	case strings.Contains(lower, "pen") || strings.Contains(lower, "s/") || strings.Contains(lower, "soles"):
		return "PEN"
	case strings.Contains(lower, "mxn") || strings.Contains(lower, "pesos"):
		return "MXN"
	default:
		return "USD"
	}
}

func parseAmountCents(text string) (int64, bool) {
	matches := amountPattern.FindAllStringSubmatch(text, -1)
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		raw := strings.ReplaceAll(m[1], ",", "")
		val, err := strconv.ParseFloat(raw, 64)
		if err != nil || val <= 0 || math.IsNaN(val) || math.IsInf(val, 0) {
			continue
		}
		cents := int64(math.Round(val * 100))
		if cents > 0 {
			return cents, true
		}
	}
	return 0, false
}

func formatMoney(cents int64, currency string) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	dollars := cents / 100
	rem := cents % 100
	return fmt.Sprintf("%s%s %s.%02d", sign, currency, formatWithCommas(dollars), rem)
}

func formatWithCommas(n int64) string {
	s := strconv.FormatInt(n, 10)
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		b.WriteString(s[:rem])
		if len(s) > rem {
			b.WriteByte(',')
		}
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

func hasAny(text string, keywords ...string) bool {
	for _, kw := range keywords {
		if strings.Contains(text, kw) {
			return true
		}
	}
	return false
}
