import { useEffect, useState } from "react";
import {
  PERIOD_STATUSES,
  PROVENANCE_SOURCES,
  type Account,
  type AccountingPeriod,
  type EditableLedgerLine,
  type LedgerValidationResult,
  type ValidateLedgerRequest,
} from "@/modules/ledger/model/ledger";
import { cn } from "@/shared/lib/cn";
import {
  ACCOUNT_PRESETS,
  CURRENCIES,
  CURRENCY_LIST,
  formatCents,
  formatCentsForInput,
  generateEntryReference,
  getAccountName,
  parseAmountToCents,
} from "@/shared/lib/format";
import { BADGE_TONE, Badge } from "@/shared/ui/Badge";
import { BUTTON_SIZE, BUTTON_VARIANT, Button } from "@/shared/ui/Button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/shared/ui/Card";
import {
  AlertCircleIcon,
  CheckIcon,
  LockIcon,
  PlusIcon,
  SparklesIcon,
  TrashIcon,
} from "@/shared/ui/Icons";
import { Input } from "@/shared/ui/Input";
import { Select } from "@/shared/ui/Select";

export interface LedgerValidatorFormProps {
  initialDraft: ValidateLedgerRequest | null;
  periods: readonly AccountingPeriod[];
  selectedPeriod: string;
  accounts: readonly Account[];
  validating: boolean;
  posting: boolean;
  validationResult: LedgerValidationResult | null;
  postError: string | null;
  onPeriodChange: (period: string) => void;
  onValidate: (payload: ValidateLedgerRequest) => Promise<void>;
  onPost: (payload: ValidateLedgerRequest) => Promise<boolean>;
  onClearDraft?: () => void;
}

function createEmptyLine(index: number): EditableLedgerLine {
  return {
    id: `line-${Date.now()}-${index}-${Math.random().toString(36).slice(2, 6)}`,
    accountCode: "",
    description: "",
    debitInput: "",
    creditInput: "",
  };
}

function createDefaultLines(): EditableLedgerLine[] {
  return [
    {
      id: "default-1",
      accountCode: "1101",
      description: "Cash received from consulting engagement",
      debitInput: "2500.00",
      creditInput: "",
    },
    {
      id: "default-2",
      accountCode: "4101",
      description: "Consulting revenue recognized",
      debitInput: "",
      creditInput: "2500.00",
    },
  ];
}

export function LedgerValidatorForm({
  initialDraft,
  periods,
  selectedPeriod,
  accounts,
  validating,
  posting,
  validationResult,
  postError,
  onPeriodChange,
  onValidate,
  onPost,
  onClearDraft,
}: Readonly<LedgerValidatorFormProps>) {
  const [reference, setReference] = useState("JE-2026-0105");
  const [currency, setCurrency] = useState<string>(CURRENCIES.USD);
  const [lines, setLines] = useState<EditableLedgerLine[]>(createDefaultLines);

  useEffect(() => {
    if (!initialDraft) {
      return;
    }
    setReference(initialDraft.reference || generateEntryReference());
    setCurrency(initialDraft.currency || CURRENCIES.USD);
    if (initialDraft.period) {
      onPeriodChange(initialDraft.period);
    }
    setLines(
      initialDraft.lines.map((line, index) => ({
        id: `draft-${index}-${Date.now()}`,
        accountCode: line.accountCode,
        description: line.description ?? "",
        debitInput: formatCentsForInput(line.debitCents),
        creditInput: formatCentsForInput(line.creditCents),
      })),
    );
  }, [initialDraft]);

  const accountCatalog =
    accounts.length > 0
      ? accounts.map((item) => ({
          code: item.code,
          name: item.name,
          type: item.type,
        }))
      : ACCOUNT_PRESETS;

  function resolveAccountLabel(code: string): string {
    const match = accountCatalog.find((item) => item.code === code.trim());
    return match ? match.name : getAccountName(code);
  }

  const totalDebitCents = lines.reduce(
    (sum, line) => sum + parseAmountToCents(line.debitInput),
    0,
  );
  const totalCreditCents = lines.reduce(
    (sum, line) => sum + parseAmountToCents(line.creditInput),
    0,
  );
  const differenceCents = totalDebitCents - totalCreditCents;
  const isLocallyBalanced =
    totalDebitCents > 0 &&
    totalDebitCents === totalCreditCents &&
    lines.length >= 2;

  const activePeriodRecord = periods.find(
    (item) => item.period === selectedPeriod,
  );
  const isSelectedPeriodClosed =
    activePeriodRecord?.status === PERIOD_STATUSES.CLOSED;

  function buildPayload(): ValidateLedgerRequest {
    return {
      reference: reference.trim(),
      currency: currency.trim().toUpperCase() || CURRENCIES.USD,
      period: selectedPeriod,
      lines: lines.map((line) => ({
        accountCode: line.accountCode.trim(),
        description: line.description.trim() || undefined,
        debitCents: parseAmountToCents(line.debitInput),
        creditCents: parseAmountToCents(line.creditInput),
      })),
      provenance: initialDraft?.provenance ?? {
        sourceType: PROVENANCE_SOURCES.MANUAL,
        confidence: 1,
      },
    };
  }

  function updateLine(
    id: string,
    field: keyof Omit<EditableLedgerLine, "id">,
    value: string,
  ) {
    setLines((prev) =>
      prev.map((line) => {
        if (line.id !== id) {
          return line;
        }
        if (field === "debitInput" && value.trim().length > 0) {
          return { ...line, debitInput: value, creditInput: "" };
        }
        if (field === "creditInput" && value.trim().length > 0) {
          return { ...line, creditInput: value, debitInput: "" };
        }
        return { ...line, [field]: value };
      }),
    );
  }

  function handleAddLine() {
    setLines((prev) => [...prev, createEmptyLine(prev.length + 1)]);
  }

  function handleRemoveLine(id: string) {
    if (lines.length <= 2) {
      return;
    }
    setLines((prev) => prev.filter((line) => line.id !== id));
  }

  async function handleValidateClick() {
    await onValidate(buildPayload());
  }

  async function handlePostClick() {
    const posted = await onPost(buildPayload());
    if (posted) {
      setReference(generateEntryReference());
      setLines([createEmptyLine(1), createEmptyLine(2)]);
      onClearDraft?.();
    }
  }

  const currencyOptions = CURRENCY_LIST.map((code) => ({
    value: code,
    label: code,
  }));

  const periodOptions =
    periods.length > 0
      ? periods.map((item) => ({
          value: item.period,
          label: `${item.period} (${item.status === PERIOD_STATUSES.OPEN ? "Open" : "Closed"})`,
        }))
      : [{ value: selectedPeriod, label: `${selectedPeriod} (Open)` }];

  return (
    <Card>
      <CardHeader className="border-b border-subtle">
        <div>
          <div className="flex flex-wrap items-center gap-2">
            <CardTitle>Journal Entry Composer</CardTitle>
            {initialDraft ? (
              <Badge tone={BADGE_TONE.AI}>
                <SparklesIcon size={12} />
                Loaded from Copilot
              </Badge>
            ) : null}
            {isSelectedPeriodClosed ? (
              <Badge tone={BADGE_TONE.WARNING}>
                <LockIcon size={11} />
                Period {selectedPeriod} Closed
              </Badge>
            ) : null}
          </div>
          <CardDescription className="mt-1">
            Build multi-line double-entry postings validated through the
            hexagonal LedgerValidatorPort.
          </CardDescription>
        </div>

        <Badge
          tone={
            isLocallyBalanced
              ? BADGE_TONE.SUCCESS
              : differenceCents === 0
                ? BADGE_TONE.NEUTRAL
                : BADGE_TONE.DANGER
          }
        >
          {isLocallyBalanced
            ? "Balanced"
            : differenceCents === 0
              ? "Draft"
              : "Out of balance"}
        </Badge>
      </CardHeader>

      <CardContent className="pt-5">
        <datalist id="account-presets-list">
          {accountCatalog.map((preset) => (
            <option
              key={preset.code}
              value={preset.code}
              label={`${preset.code} — ${preset.name} (${preset.type})`}
            />
          ))}
        </datalist>

        <div className="grid grid-cols-1 gap-3 sm:grid-cols-[1fr_auto_160px_130px]">
          <Input
            id="entry-reference"
            label="Reference Code"
            value={reference}
            onChange={(event) => setReference(event.target.value)}
            placeholder="JE-2026-0105"
            className="font-mono"
          />
          <div className="flex items-end">
            <Button
              variant={BUTTON_VARIANT.SECONDARY}
              onClick={() => setReference(generateEntryReference())}
              className="w-full sm:w-auto"
            >
              Auto-Generate
            </Button>
          </div>
          <Select
            id="entry-period"
            label="Accounting Period"
            value={selectedPeriod}
            onChange={(event) => onPeriodChange(event.target.value)}
            options={periodOptions}
            className="font-mono"
          />
          <Select
            id="entry-currency"
            label="Currency"
            value={currency}
            onChange={(event) => setCurrency(event.target.value)}
            options={currencyOptions}
          />
        </div>

        <div className="mt-5 overflow-x-auto rounded-xl border border-subtle bg-background">
          <table className="w-full min-w-[640px] border-collapse text-left text-xs">
            <thead>
              <tr className="border-b border-subtle bg-elevated/60 text-[11px] font-medium uppercase tracking-wider text-faint">
                <th className="w-40 px-3 py-2.5">Account</th>
                <th className="px-3 py-2.5">Description</th>
                <th className="w-36 px-3 py-2.5 text-right">Debit</th>
                <th className="w-36 px-3 py-2.5 text-right">Credit</th>
                <th className="w-12 px-2 py-2.5 text-center">Action</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-subtle">
              {lines.map((line, index) => {
                const accountLabel = line.accountCode.trim()
                  ? resolveAccountLabel(line.accountCode)
                  : "Select or enter code";
                return (
                  <tr key={line.id} className="group">
                    <td className="px-2.5 py-2 align-top">
                      <input
                        list="account-presets-list"
                        value={line.accountCode}
                        onChange={(event) =>
                          updateLine(line.id, "accountCode", event.target.value)
                        }
                        placeholder="1101"
                        aria-label={`Line ${index + 1} account code`}
                        className="h-8 w-full rounded-lg border border-input bg-card px-2.5 font-mono text-xs text-foreground placeholder:text-faint transition-colors focus-visible:border-ring focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
                      />
                      <span className="mt-1 block truncate text-[10px] text-faint">
                        {accountLabel}
                      </span>
                    </td>
                    <td className="px-2.5 py-2 align-top">
                      <input
                        value={line.description}
                        onChange={(event) =>
                          updateLine(line.id, "description", event.target.value)
                        }
                        placeholder="Line memo or narration"
                        aria-label={`Line ${index + 1} description`}
                        className="h-8 w-full rounded-lg border border-input bg-card px-2.5 text-xs text-foreground placeholder:text-faint transition-colors focus-visible:border-ring focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
                      />
                    </td>
                    <td className="px-2.5 py-2 align-top">
                      <input
                        type="number"
                        min={0}
                        step="0.01"
                        value={line.debitInput}
                        onChange={(event) =>
                          updateLine(line.id, "debitInput", event.target.value)
                        }
                        placeholder="0.00"
                        aria-label={`Line ${index + 1} debit`}
                        className="h-8 w-full rounded-lg border border-input bg-card px-2.5 text-right font-mono text-xs tabular-nums text-foreground placeholder:text-faint transition-colors focus-visible:border-ring focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
                      />
                    </td>
                    <td className="px-2.5 py-2 align-top">
                      <input
                        type="number"
                        min={0}
                        step="0.01"
                        value={line.creditInput}
                        onChange={(event) =>
                          updateLine(line.id, "creditInput", event.target.value)
                        }
                        placeholder="0.00"
                        aria-label={`Line ${index + 1} credit`}
                        className="h-8 w-full rounded-lg border border-input bg-card px-2.5 text-right font-mono text-xs tabular-nums text-foreground placeholder:text-faint transition-colors focus-visible:border-ring focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
                      />
                    </td>
                    <td className="px-2 py-2 text-center align-top">
                      <button
                        type="button"
                        onClick={() => handleRemoveLine(line.id)}
                        disabled={lines.length <= 2}
                        aria-label={`Remove line ${index + 1}`}
                        className="inline-flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg text-faint transition-colors hover:bg-subtle-fill hover:text-negative focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-30"
                      >
                        <TrashIcon size={14} />
                      </button>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>

        <div className="mt-3 flex flex-wrap items-center justify-between gap-3">
          <Button
            variant={BUTTON_VARIANT.GHOST}
            size={BUTTON_SIZE.SM}
            onClick={handleAddLine}
          >
            <PlusIcon size={14} />
            <span>Add Line</span>
          </Button>

          <div className="flex flex-wrap items-center gap-4 rounded-xl border border-subtle bg-elevated/70 px-4 py-2 text-xs">
            <div className="flex items-center gap-1.5">
              <span className="text-faint">Total Debit</span>
              <span className="font-mono font-semibold tabular-nums text-info">
                {formatCents(totalDebitCents, currency)}
              </span>
            </div>
            <div className="h-3.5 w-px bg-subtle" />
            <div className="flex items-center gap-1.5">
              <span className="text-faint">Total Credit</span>
              <span className="font-mono font-semibold tabular-nums text-positive">
                {formatCents(totalCreditCents, currency)}
              </span>
            </div>
            <div className="h-3.5 w-px bg-subtle" />
            <div className="flex items-center gap-1.5">
              <span className="text-faint">Delta</span>
              <span
                className={cn(
                  "font-mono font-semibold tabular-nums",
                  differenceCents === 0 ? "text-positive" : "text-negative",
                )}
              >
                {formatCents(Math.abs(differenceCents), currency)}
              </span>
            </div>
          </div>
        </div>

        {validationResult ? (
          <div
            className={cn(
              "mt-4 rounded-xl border p-3.5 text-xs",
              validationResult.balanced
                ? "border-positive-border bg-positive-soft"
                : "border-negative-border bg-negative-soft",
            )}
          >
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="flex items-center gap-2 font-medium text-ink">
                {validationResult.balanced ? (
                  <CheckIcon size={15} className="text-positive" />
                ) : (
                  <AlertCircleIcon size={15} className="text-negative" />
                )}
                <span>
                  {validationResult.balanced
                    ? "Double-entry equation verified and ready to post."
                    : "Entry failed double-entry validation."}
                </span>
              </div>
              <span className="rounded-md border border-subtle bg-background/70 px-2 py-0.5 font-mono text-[11px] text-muted-foreground">
                {validationResult.engine}
              </span>
            </div>
            {validationResult.errors.length > 0 ? (
              <ul className="mt-2 list-disc space-y-1 pl-5 text-negative">
                {validationResult.errors.map((err) => (
                  <li key={err}>{err}</li>
                ))}
              </ul>
            ) : null}
          </div>
        ) : null}

        {postError ? (
          <div
            role="alert"
            className="mt-4 flex items-start gap-2.5 rounded-xl border border-negative-border bg-negative-soft p-3.5 text-xs text-negative"
          >
            <AlertCircleIcon size={15} className="mt-0.5 shrink-0" />
            <div>
              <p className="font-semibold">Posting rejected</p>
              <p className="mt-0.5 opacity-90">{postError}</p>
            </div>
          </div>
        ) : null}

        <div className="mt-5 flex flex-wrap items-center justify-end gap-2 border-t border-subtle pt-4">
          <Button
            variant={BUTTON_VARIANT.SECONDARY}
            onClick={handleValidateClick}
            disabled={validating || posting}
          >
            {validating ? "Validating..." : "Validate Entry"}
          </Button>
          <Button
            onClick={handlePostClick}
            disabled={posting || validating || !isLocallyBalanced}
          >
            {posting ? "Posting..." : "Post to Ledger"}
          </Button>
        </div>
      </CardContent>
    </Card>
  );
}
