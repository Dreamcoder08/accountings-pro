package ruleengine

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/accountings-pro/api/internal/copilot/domain"
	ledgerdomain "github.com/accountings-pro/api/internal/ledger/domain"
)

type parsedDocument struct {
	format      string
	vendor      string
	reference   string
	currency    string
	amountCents int64
	parsedAmt   bool
	description string
}

var (
	xmlAmountPattern   = regexp.MustCompile(`(?is)<(?:cbc:)?(?:PayableAmount|TaxInclusiveAmount|LineExtensionAmount|Amount|Total)[^>]*>([0-9]+(?:[.,][0-9]{1,2})?)</`)
	xmlCurrencyAttr    = regexp.MustCompile(`(?is)currencyID=["']([A-Za-z]{3})["']`)
	xmlIDPattern       = regexp.MustCompile(`(?is)<(?:cbc:)?(?:ID|InvoiceNumber|Reference)[^>]*>([^<]+)</`)
	xmlVendorPattern   = regexp.MustCompile(`(?is)<(?:cbc:)?(?:RegistrationName|Supplier|Vendor|PartyName|Name)[^>]*>([^<]+)</`)
	xmlDescPattern     = regexp.MustCompile(`(?is)<(?:cbc:)?(?:Description|Note)[^>]*>([^<]+)</`)
	refLinePattern     = regexp.MustCompile(`(?im)(?:invoice|inv|receipt|rec|ref|reference)\s*(?:#|:|no\.?)\s*([A-Za-z0-9._-]+)`)
	vendorLinePattern  = regexp.MustCompile(`(?im)^(?:vendor|supplier|merchant|payee|from|cliente|customer)\s*:\s*(.+)$`)
	totalLinePattern   = regexp.MustCompile(`(?im)(?:total|amount|subtotal|net|payable)\s*[:=]?\s*(?:\$|€|S/\s*)?(\d{1,3}(?:,\d{3})+(?:\.\d{1,2})?|\d+(?:\.\d{1,2})?)`)
	currencyCodeRegexp = regexp.MustCompile(`\b(USD|EUR|PEN|MXN|GBP|CAD)\b`)
)

func (e *Engine) IngestDocument(ctx context.Context, req domain.IngestRequest) (domain.AssistResponse, error) {
	now := e.clock().UTC()
	id := e.ids.NewID()

	doc := extractDocumentFields(req)
	combinedContext := strings.ToLower(strings.Join([]string{
		req.FileName, doc.vendor, doc.description, req.Notes, req.Content,
	}, " "))

	if doc.amountCents <= 0 {
		if cents, ok := parseAmountCents(req.Content + " " + req.Notes); ok {
			doc.amountCents = cents
			doc.parsedAmt = true
		} else {
			doc.amountCents = 250000
		}
	}
	if doc.currency == "" {
		doc.currency = detectCurrency(req.Content + " " + req.Notes)
	}
	if doc.reference == "" {
		doc.reference = buildDocReference(req.FileName, now.Format("0102-1504"))
	}

	debitCode, creditCode, debitDesc, creditDesc := classifyAccounts(combinedContext, doc.vendor)
	if doc.description != "" {
		debitDesc = doc.description
	}

	confidence := 0.91
	switch doc.format {
	case "text":
		confidence = 0.82
	}
	if !doc.parsedAmt {
		confidence = 0.72
	}
	if debitCode == "5301" && creditCode == "2101" && doc.format == "text" && doc.vendor == "" {
		confidence = min(confidence, 0.76)
	}

	summary := fmt.Sprintf(
		"Ingested %s document %q (%s) and drafted a balanced %s journal entry for %s.",
		strings.ToUpper(doc.format),
		req.FileName,
		doc.reference,
		formatMoney(doc.amountCents, doc.currency),
		doc.currency,
	)

	reasoning := []string{
		fmt.Sprintf("Parsed %s payload from %s (extracted reference %s).", strings.ToUpper(doc.format), req.FileName, doc.reference),
		fmt.Sprintf("Debits %s (%s) and credits %s (%s) for %s.", debitCode, ledgerdomain.AccountName(debitCode), creditCode, ledgerdomain.AccountName(creditCode), formatMoney(doc.amountCents, doc.currency)),
	}
	if doc.vendor != "" {
		reasoning = append(reasoning, fmt.Sprintf("Identified counterparty/vendor: %s.", doc.vendor))
	}
	if !doc.parsedAmt {
		reasoning = append(reasoning, "No explicit monetary total was detected in the document; defaulted to 2,500.00 for human review.")
	}

	provenance := ledgerdomain.EntryProvenance{
		SourceType: ledgerdomain.SourceDocument,
		SourceRef:  req.FileName,
		Confidence: confidence,
		Reasoning:  strings.Join(reasoning, " "),
	}

	draft := ledgerdomain.JournalEntry{
		Reference: doc.reference,
		Currency:  doc.currency,
		Period:    ledgerdomain.DefaultPeriod,
		Lines: []ledgerdomain.LedgerLine{
			{
				AccountCode: debitCode,
				Description: debitDesc,
				DebitCents:  doc.amountCents,
				CreditCents: 0,
			},
			{
				AccountCode: creditCode,
				Description: creditDesc,
				DebitCents:  0,
				CreditCents: doc.amountCents,
			},
		},
		Provenance: &provenance,
	}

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
		ID:         id,
		Intent:     domain.IntentIngestDocument,
		Summary:    summary,
		Reasoning:  reasoning,
		Engine:     EngineName,
		Confidence: confidence,
		Provenance: provenance,
		DraftEntry: &draft,
		SuggestedFollowUps: []string{
			"Post this drafted entry to the immutable ledger",
			"Analyze current trial balance summary",
			"Check open governed autonomy exceptions",
		},
		CreatedAt: now,
	}, nil
}

func extractDocumentFields(req domain.IngestRequest) parsedDocument {
	ext := strings.ToLower(filepath.Ext(req.FileName))
	mime := strings.ToLower(req.MimeType)
	trimmed := strings.TrimSpace(req.Content)

	switch {
	case ext == ".json" || strings.Contains(mime, "json") || strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "["):
		if doc, ok := parseJSONDocument(trimmed); ok {
			return doc
		}
	case ext == ".xml" || strings.Contains(mime, "xml") || strings.HasPrefix(trimmed, "<"):
		if doc, ok := parseXMLDocument(trimmed); ok {
			return doc
		}
	case ext == ".csv" || strings.Contains(mime, "csv"):
		if doc, ok := parseCSVDocument(trimmed); ok {
			return doc
		}
	}
	return parseTextDocument(trimmed)
}

func parseJSONDocument(raw string) (parsedDocument, bool) {
	var obj map[string]any
	if err := json.Unmarshal([]byte(raw), &obj); err != nil {
		var arr []map[string]any
		if arrErr := json.Unmarshal([]byte(raw), &arr); arrErr != nil || len(arr) == 0 {
			return parsedDocument{}, false
		}
		obj = arr[0]
	}

	doc := parsedDocument{format: "json"}
	doc.reference = firstJSONString(obj, "reference", "invoiceNumber", "invoice_number", "invoiceId", "id", "number")
	doc.vendor = firstJSONString(obj, "vendor", "supplier", "merchant", "customer", "client", "payee")
	doc.description = firstJSONString(obj, "description", "memo", "category", "service", "concept")
	doc.currency = strings.ToUpper(firstJSONString(obj, "currency", "curr", "currencyCode"))

	if cents, ok := firstJSONCents(obj, "amountCents", "totalCents", "amount_cents", "total_cents"); ok {
		doc.amountCents = cents
		doc.parsedAmt = true
	} else if amt, ok := firstJSONMoney(obj, "total", "amount", "grandTotal", "netAmount", "subtotal"); ok {
		doc.amountCents = amt
		doc.parsedAmt = true
	}

	return doc, true
}

func parseXMLDocument(raw string) (parsedDocument, bool) {
	// Verify basic XML structure via decoder before extracting UBL/invoice tags.
	dec := xml.NewDecoder(strings.NewReader(raw))
	validTokens := 0
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil && validTokens == 0 {
			return parsedDocument{}, false
		}
		if _, ok := tok.(xml.StartElement); ok {
			validTokens++
		}
		if err != nil {
			break
		}
	}

	doc := parsedDocument{format: "xml"}
	if m := xmlIDPattern.FindStringSubmatch(raw); len(m) > 1 {
		doc.reference = strings.TrimSpace(m[1])
	}
	if m := xmlVendorPattern.FindStringSubmatch(raw); len(m) > 1 {
		doc.vendor = strings.TrimSpace(m[1])
	}
	if m := xmlDescPattern.FindStringSubmatch(raw); len(m) > 1 {
		doc.description = strings.TrimSpace(m[1])
	}
	if m := xmlCurrencyAttr.FindStringSubmatch(raw); len(m) > 1 {
		doc.currency = strings.ToUpper(strings.TrimSpace(m[1]))
	}
	if m := xmlAmountPattern.FindStringSubmatch(raw); len(m) > 1 {
		if cents, ok := parseAmountCents(m[1]); ok {
			doc.amountCents = cents
			doc.parsedAmt = true
		}
	}
	return doc, true
}

func parseCSVDocument(raw string) (parsedDocument, bool) {
	reader := csv.NewReader(strings.NewReader(raw))
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil || len(rows) == 0 {
		return parsedDocument{}, false
	}

	doc := parsedDocument{format: "csv"}
	if len(rows) == 1 {
		parseCSVRowWithoutHeader(rows[0], &doc)
		return doc, true
	}

	headers := rows[0]
	var totalCents int64
	parsedAny := false

	for _, row := range rows[1:] {
		if len(row) == 0 {
			continue
		}
		rowHandled := false
		for i, val := range row {
			val = strings.TrimSpace(val)
			if val == "" || i >= len(headers) {
				continue
			}
			h := strings.ToLower(strings.TrimSpace(headers[i]))
			switch {
			case strings.Contains(h, "ref") || strings.Contains(h, "invoice") || h == "id":
				if doc.reference == "" {
					doc.reference = val
				}
				rowHandled = true
			case strings.Contains(h, "vendor") || strings.Contains(h, "supplier") || strings.Contains(h, "merchant") || strings.Contains(h, "payee"):
				if doc.vendor == "" {
					doc.vendor = val
				}
				rowHandled = true
			case strings.Contains(h, "desc") || strings.Contains(h, "memo") || strings.Contains(h, "item"):
				if doc.description == "" {
					doc.description = val
				}
				rowHandled = true
			case strings.Contains(h, "curr"):
				if doc.currency == "" {
					doc.currency = strings.ToUpper(val)
				}
				rowHandled = true
			case strings.Contains(h, "amount") || strings.Contains(h, "total") || strings.Contains(h, "debit") || strings.Contains(h, "price"):
				if cents, ok := parseAmountCents(val); ok {
					totalCents += cents
					parsedAny = true
				}
				rowHandled = true
			}
		}
		if !rowHandled {
			parseCSVRowWithoutHeader(row, &doc)
		}
	}

	if parsedAny && totalCents > 0 {
		doc.amountCents = totalCents
		doc.parsedAmt = true
	} else if !doc.parsedAmt {
		for _, row := range rows[1:] {
			parseCSVRowWithoutHeader(row, &doc)
		}
	}
	return doc, true
}

func parseCSVRowWithoutHeader(row []string, doc *parsedDocument) {
	for _, cell := range row {
		trimmed := strings.TrimSpace(cell)
		if trimmed == "" {
			continue
		}
		if doc.currency == "" && currencyCodeRegexp.MatchString(strings.ToUpper(trimmed)) {
			doc.currency = currencyCodeRegexp.FindString(strings.ToUpper(trimmed))
			continue
		}
		if cents, ok := parseAmountCents(trimmed); ok && !doc.parsedAmt && !strings.Contains(trimmed, "-") {
			doc.amountCents = cents
			doc.parsedAmt = true
			continue
		}
		if doc.vendor == "" && !strings.Contains(trimmed, "-") {
			doc.vendor = trimmed
		}
	}
}

func parseTextDocument(raw string) parsedDocument {
	doc := parsedDocument{format: "text"}
	if m := refLinePattern.FindStringSubmatch(raw); len(m) > 1 {
		doc.reference = strings.TrimSpace(m[1])
	}
	if m := vendorLinePattern.FindStringSubmatch(raw); len(m) > 1 {
		doc.vendor = strings.TrimSpace(m[1])
	}
	if m := totalLinePattern.FindStringSubmatch(raw); len(m) > 1 {
		if cents, ok := parseAmountCents(m[1]); ok {
			doc.amountCents = cents
			doc.parsedAmt = true
		}
	}
	if !doc.parsedAmt {
		if cents, ok := parseAmountCents(raw); ok {
			doc.amountCents = cents
			doc.parsedAmt = true
		}
	}
	doc.currency = detectCurrency(raw)
	return doc
}

func classifyAccounts(lowerText, vendor string) (debitCode, creditCode, debitDesc, creditDesc string) {
	suffix := ""
	if strings.TrimSpace(vendor) != "" {
		suffix = " (" + strings.TrimSpace(vendor) + ")"
	}
	switch {
	case hasAny(lowerText, "aws", "gcp", "azure", "cloud", "hosting", "server", "compute", "datadog"):
		return "5201", "2101", "Cloud infrastructure expense" + suffix, "Cloud vendor invoice payable" + suffix
	case hasAny(lowerText, "payroll", "salary", "salaries", "nomina", "nómina", "gusto", "rippling"):
		return "5101", "2201", "Payroll expense accrual" + suffix, "Salaries payable" + suffix
	case hasAny(lowerText, "tax", "vat", "iva", "igv", "irs", "sunat"):
		return "2301", "1101", "Tax remittance settlement" + suffix, "Cash disbursement for tax"
	case hasAny(lowerText, "consulting", "client", "customer", "saas", "subscription", "sales", "receivable", "revenue"):
		credit := "4101"
		creditLabel := "Consulting services revenue" + suffix
		if hasAny(lowerText, "saas", "subscription") {
			credit = "4102"
			creditLabel = "SaaS subscription revenue" + suffix
		}
		return "1201", credit, "Customer invoice receivable" + suffix, creditLabel
	case hasAny(lowerText, "hardware", "laptop", "equipment", "macbook", "workstation", "server rack"):
		return "1501", "2101", "Equipment & software asset" + suffix, "Vendor payable" + suffix
	default:
		return "5301", "2101", "Operating expense" + suffix, "Accounts payable" + suffix
	}
}

func detectCurrency(text string) string {
	if m := currencyCodeRegexp.FindString(strings.ToUpper(text)); m != "" {
		return m
	}
	return parseCurrency(strings.ToLower(text))
}

func buildDocReference(fileName, suffix string) string {
	base := strings.TrimSuffix(filepath.Base(fileName), filepath.Ext(fileName))
	clean := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' {
			return r
		}
		return '-'
	}, base)
	clean = strings.Trim(strings.ToUpper(clean), "-")
	if len(clean) > 16 {
		clean = clean[:16]
	}
	if clean == "" {
		return "DOC-" + suffix
	}
	return "DOC-" + clean
}

func firstJSONString(obj map[string]any, keys ...string) string {
	for _, k := range keys {
		for objKey, val := range obj {
			if strings.EqualFold(objKey, k) {
				if s, ok := val.(string); ok && strings.TrimSpace(s) != "" {
					return strings.TrimSpace(s)
				}
			}
		}
	}
	return ""
}

func firstJSONCents(obj map[string]any, keys ...string) (int64, bool) {
	for _, k := range keys {
		for objKey, val := range obj {
			if strings.EqualFold(objKey, k) {
				switch v := val.(type) {
				case float64:
					if v > 0 {
						return int64(math.Round(v)), true
					}
				case string:
					if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil && n > 0 {
						return n, true
					}
				}
			}
		}
	}
	return 0, false
}

func firstJSONMoney(obj map[string]any, keys ...string) (int64, bool) {
	for _, k := range keys {
		for objKey, val := range obj {
			if strings.EqualFold(objKey, k) {
				switch v := val.(type) {
				case float64:
					if v > 0 {
						return int64(math.Round(v * 100)), true
					}
				case string:
					if cents, ok := parseAmountCents(v); ok {
						return cents, true
					}
				}
			}
		}
	}
	return 0, false
}
