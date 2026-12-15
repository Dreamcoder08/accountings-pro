import {
  useEffect,
  useRef,
  useState,
  type FormEvent,
  type KeyboardEvent,
} from "react";
import {
  ingestCopilotDocument,
  requestCopilotAssist,
} from "@/modules/copilot/api/copilot-api";
import {
  COPILOT_INTENT_LABELS,
  type CopilotIngestRequest,
  type CopilotTurn,
} from "@/modules/copilot/model/copilot";
import { DocumentDropzone } from "@/modules/copilot/ui/DocumentDropzone";
import { DraftEntryArtifact } from "@/modules/copilot/ui/DraftEntryArtifact";
import type {
  LedgerSummaryResponse,
  ValidateLedgerRequest,
} from "@/modules/ledger/model/ledger";
import { TemplateCard } from "@/modules/templates/ui/TemplateCard";
import { cn } from "@/shared/lib/cn";
import { formatCents, formatConfidence } from "@/shared/lib/format";
import { BADGE_TONE, Badge } from "@/shared/ui/Badge";
import { BUTTON_SIZE, BUTTON_VARIANT, Button } from "@/shared/ui/Button";
import {
  AlertCircleIcon,
  ArrowRightIcon,
  ChevronDownIcon,
  FileTextIcon,
  SendIcon,
  SparklesIcon,
  UploadIcon,
} from "@/shared/ui/Icons";
import { Skeleton } from "@/shared/ui/Skeleton";
import { TOAST_TONE, type ToastTone } from "@/shared/ui/Toast";

const SUGGESTED_PROMPTS: readonly string[] = [
  "Draft a $4,500 payroll accrual entry",
  "Record $2,400 consulting revenue invoice",
  "Analyze current trial balance",
  "Recommend cashflow templates",
];

export interface CopilotCanvasContainerProps {
  summary: LedgerSummaryResponse | null;
  templateCount: number;
  pendingPrompt: string | null;
  onConsumePendingPrompt: () => void;
  onOpenDraftInLedger: (draft: ValidateLedgerRequest) => void;
  onNavigateToTemplates: () => void;
  onLedgerMutated: () => Promise<void>;
  onNotify: (title: string, description: string, tone: ToastTone) => void;
}

export function CopilotCanvasContainer({
  summary,
  templateCount,
  pendingPrompt,
  onConsumePendingPrompt,
  onOpenDraftInLedger,
  onNavigateToTemplates,
  onLedgerMutated,
  onNotify,
}: Readonly<CopilotCanvasContainerProps>) {
  const [promptInput, setPromptInput] = useState("");
  const [turns, setTurns] = useState<CopilotTurn[]>([]);
  const [submitting, setSubmitting] = useState(false);
  const [showDropzoneInThread, setShowDropzoneInThread] = useState(false);
  const [openReasoningIds, setOpenReasoningIds] = useState<
    Record<string, boolean>
  >({});
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const bottomRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    textareaRef.current?.focus();
  }, []);

  useEffect(() => {
    if (!pendingPrompt) {
      return;
    }
    const text = pendingPrompt;
    onConsumePendingPrompt();
    void submitPrompt(text);
  }, [pendingPrompt]);

  async function submitPrompt(rawPrompt: string) {
    const clean = rawPrompt.trim();
    if (clean.length === 0 || submitting) {
      return;
    }

    const turnId = `turn-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`;
    setPromptInput("");
    setSubmitting(true);
    setTurns((prev) => [
      ...prev,
      {
        id: turnId,
        prompt: clean,
        response: null,
        error: null,
        pending: true,
      },
    ]);

    requestAnimationFrame(() => {
      bottomRef.current?.scrollIntoView({ behavior: "smooth" });
    });

    try {
      const response = await requestCopilotAssist(clean);
      setTurns((prev) =>
        prev.map((turn) =>
          turn.id === turnId
            ? { ...turn, response, pending: false, error: null }
            : turn,
        ),
      );
    } catch (err) {
      const message =
        err instanceof Error ? err.message : "Unable to reach Copilot engine.";
      setTurns((prev) =>
        prev.map((turn) =>
          turn.id === turnId
            ? { ...turn, pending: false, error: message }
            : turn,
        ),
      );
    } finally {
      setSubmitting(false);
      requestAnimationFrame(() => {
        bottomRef.current?.scrollIntoView({ behavior: "smooth" });
      });
    }
  }

  async function handleIngestDocument(payload: CopilotIngestRequest) {
    if (submitting) {
      return;
    }
    const notes = promptInput.trim() || payload.notes;
    const turnId = `turn-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`;
    setPromptInput("");
    setShowDropzoneInThread(false);
    setSubmitting(true);

    setTurns((prev) => [
      ...prev,
      {
        id: turnId,
        prompt: notes
          ? `Ingest ${payload.fileName}: ${notes}`
          : `Ingest document ${payload.fileName}`,
        document: {
          fileName: payload.fileName,
          mimeType: payload.mimeType,
        },
        response: null,
        error: null,
        pending: true,
      },
    ]);

    requestAnimationFrame(() => {
      bottomRef.current?.scrollIntoView({ behavior: "smooth" });
    });

    try {
      const response = await ingestCopilotDocument({
        ...payload,
        notes: notes || undefined,
      });
      setTurns((prev) =>
        prev.map((turn) =>
          turn.id === turnId
            ? { ...turn, response, pending: false, error: null }
            : turn,
        ),
      );
      onNotify(
        "Document ingested",
        `Extracted balanced draft from ${payload.fileName}.`,
        TOAST_TONE.SUCCESS,
      );
    } catch (err) {
      const message =
        err instanceof Error
          ? err.message
          : "Unable to ingest uploaded document.";
      setTurns((prev) =>
        prev.map((turn) =>
          turn.id === turnId
            ? { ...turn, pending: false, error: message }
            : turn,
        ),
      );
      onNotify("Ingestion failed", message, TOAST_TONE.ERROR);
    } finally {
      setSubmitting(false);
      requestAnimationFrame(() => {
        bottomRef.current?.scrollIntoView({ behavior: "smooth" });
      });
    }
  }

  function handleFormSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    void submitPrompt(promptInput);
  }

  function handleTextareaKeyDown(event: KeyboardEvent<HTMLTextAreaElement>) {
    if (event.key === "Enter" && !event.shiftKey) {
      event.preventDefault();
      void submitPrompt(promptInput);
    }
  }

  function toggleReasoning(turnId: string) {
    setOpenReasoningIds((prev) => ({
      ...prev,
      [turnId]: !prev[turnId],
    }));
  }

  const hasConversation = turns.length > 0;

  return (
    <section className="mx-auto flex min-h-[calc(100vh-6rem)] w-full max-w-4xl flex-col justify-between gap-6">
      {!hasConversation ? (
        <div className="flex flex-1 flex-col items-center justify-center py-4 text-center">
          <div className="inline-flex items-center gap-2 rounded-full border border-subtle bg-card px-3 py-1 text-xs text-muted-foreground shadow-card">
            <span className="h-1.5 w-1.5 rounded-full bg-accent" />
            <span>
              Accountings Pro Copilot · Hybrid LLM &amp; Deterministic Validator
            </span>
          </div>

          <h1 className="mt-5 max-w-2xl font-display text-4xl leading-[1.08] font-normal tracking-tight text-foreground sm:text-5xl">
            What would you like to book or analyze today?
          </h1>
          <p className="mt-3 max-w-xl text-sm leading-relaxed text-muted-foreground">
            Draft balanced double-entry journal postings, ingest CSV/JSON/XML
            invoices, or inspect live trial balance metrics with full provenance.
          </p>

          <div className="mt-7 grid w-full max-w-3xl grid-cols-1 gap-3 sm:grid-cols-3">
            <div className="rounded-2xl border border-subtle bg-card px-4 py-3.5 text-left shadow-card">
              <p className="text-[11px] font-medium uppercase tracking-wider text-faint">
                Posted Volume
              </p>
              <p className="mt-1.5 font-mono text-lg font-semibold tabular-nums text-foreground">
                {summary ? formatCents(summary.totalDebitCents) : "—"}
              </p>
              <p className="mt-0.5 text-xs text-muted-foreground">
                {summary
                  ? `${summary.entryCount} balanced entries`
                  : "Syncing ledger..."}
              </p>
            </div>

            <div className="rounded-2xl border border-subtle bg-card px-4 py-3.5 text-left shadow-card">
              <p className="text-[11px] font-medium uppercase tracking-wider text-faint">
                Active Accounts
              </p>
              <p className="mt-1.5 font-mono text-lg font-semibold tabular-nums text-foreground">
                {summary ? summary.activeAccountCount : "—"}
              </p>
              <p className="mt-0.5 text-xs text-muted-foreground">
                {summary ? `Engine: ${summary.engine}` : "Checking engine..."}
              </p>
            </div>

            <div className="rounded-2xl border border-subtle bg-card px-4 py-3.5 text-left shadow-card">
              <p className="text-[11px] font-medium uppercase tracking-wider text-faint">
                Templates Ready
              </p>
              <p className="mt-1.5 font-mono text-lg font-semibold tabular-nums text-foreground">
                {templateCount}
              </p>
              <p className="mt-0.5 text-xs text-muted-foreground">
                Balance, cashflow, tax, payroll &amp; audit
              </p>
            </div>
          </div>

          <div className="mt-5 w-full max-w-3xl">
            <DocumentDropzone
              disabled={submitting}
              onIngestDocument={handleIngestDocument}
              onError={(message) =>
                onNotify("Invalid document", message, TOAST_TONE.ERROR)
              }
            />
          </div>

          <div className="mt-5 flex flex-wrap items-center justify-center gap-2">
            {SUGGESTED_PROMPTS.map((suggestion) => (
              <button
                key={suggestion}
                type="button"
                onClick={() => void submitPrompt(suggestion)}
                className="inline-flex cursor-pointer items-center gap-1.5 rounded-full border border-subtle bg-card px-3.5 py-2 text-xs text-muted-foreground transition-all hover:border-strong hover:bg-elevated hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
              >
                <SparklesIcon size={12} className="text-accent" />
                <span>{suggestion}</span>
              </button>
            ))}
          </div>
        </div>
      ) : (
        <div className="flex flex-1 flex-col gap-6 pb-4">
          <div className="flex items-center justify-between border-b border-subtle pb-3">
            <div className="flex items-center gap-2.5">
              <SparklesIcon size={16} className="text-accent" />
              <h1 className="font-display text-2xl leading-none font-normal tracking-tight text-foreground">
                AI Accounting Copilot
              </h1>
            </div>
            <Button
              variant={BUTTON_VARIANT.GHOST}
              size={BUTTON_SIZE.SM}
              onClick={() => setTurns([])}
            >
              New Thread
            </Button>
          </div>

          {turns.map((turn) => {
            const reasoningOpen = openReasoningIds[turn.id] ?? false;
            return (
              <div key={turn.id} className="flex flex-col gap-4">
                <div className="flex justify-end">
                  <div className="max-w-xl rounded-2xl border border-subtle bg-elevated px-4 py-3 text-sm text-foreground">
                    {turn.document ? (
                      <div className="mb-1.5 inline-flex items-center gap-1.5 rounded-md border border-subtle bg-background px-2 py-0.5 font-mono text-[11px] text-accent">
                        <FileTextIcon size={12} />
                        <span>{turn.document.fileName}</span>
                      </div>
                    ) : null}
                    <p>{turn.prompt}</p>
                  </div>
                </div>

                {turn.pending ? (
                  <div className="flex flex-col gap-2.5 rounded-2xl border border-subtle bg-card p-5 shadow-card">
                    <div className="flex items-center gap-2 text-xs text-muted-foreground">
                      <SparklesIcon
                        size={14}
                        className="animate-pulse text-accent"
                      />
                      <span>
                        Analyzing accounting intent and validating double-entry
                        invariants...
                      </span>
                    </div>
                    <Skeleton className="h-4 w-3/4" />
                    <Skeleton className="h-4 w-1/2" />
                  </div>
                ) : turn.error ? (
                  <div className="flex items-start gap-2.5 rounded-2xl border border-negative-border bg-negative-soft p-4 text-xs text-negative">
                    <AlertCircleIcon size={16} className="mt-0.5 shrink-0" />
                    <div>
                      <p className="font-medium">Copilot request failed</p>
                      <p className="mt-0.5 opacity-90">{turn.error}</p>
                    </div>
                  </div>
                ) : turn.response ? (
                  <div className="flex flex-col gap-4 rounded-2xl border border-subtle bg-card p-5 shadow-card">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <div className="flex flex-wrap items-center gap-2">
                        <Badge tone={BADGE_TONE.AI}>
                          <SparklesIcon size={12} />
                          {COPILOT_INTENT_LABELS[turn.response.intent]}
                        </Badge>
                        <Badge
                          tone={
                            turn.response.confidence >= 0.85
                              ? BADGE_TONE.SUCCESS
                              : turn.response.confidence >= 0.7
                                ? BADGE_TONE.INFO
                                : BADGE_TONE.WARNING
                          }
                        >
                          {formatConfidence(turn.response.confidence)} confidence
                        </Badge>
                        <span className="font-mono text-[11px] text-faint">
                          {turn.response.engine}
                        </span>
                      </div>

                      {turn.response.reasoning.length > 0 ? (
                        <button
                          type="button"
                          onClick={() => toggleReasoning(turn.id)}
                          className="inline-flex cursor-pointer items-center gap-1 rounded-md text-xs text-muted-foreground transition-colors hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
                        >
                          <span>
                            {reasoningOpen
                              ? "Hide reasoning"
                              : "View reasoning"}{" "}
                            ({turn.response.reasoning.length})
                          </span>
                          <ChevronDownIcon
                            size={13}
                            className={cn(
                              "transition-transform",
                              reasoningOpen && "rotate-180",
                            )}
                          />
                        </button>
                      ) : null}
                    </div>

                    <p className="text-sm leading-relaxed text-foreground">
                      {turn.response.summary}
                    </p>

                    {reasoningOpen && turn.response.reasoning.length > 0 ? (
                      <ol className="space-y-1.5 rounded-xl border border-subtle bg-background px-4 py-3 text-xs text-muted-foreground">
                        {turn.response.reasoning.map((step, index) => (
                          <li key={`${turn.id}-step-${index}`} className="flex gap-2">
                            <span className="font-mono text-faint">
                              {index + 1}.
                            </span>
                            <span>{step}</span>
                          </li>
                        ))}
                      </ol>
                    ) : null}

                    {turn.response.draftEntry ? (
                      <DraftEntryArtifact
                        draft={turn.response.draftEntry}
                        confidence={turn.response.confidence}
                        provenance={turn.response.provenance}
                        onOpenInLedger={onOpenDraftInLedger}
                        onLedgerMutated={onLedgerMutated}
                        onNotify={onNotify}
                      />
                    ) : null}

                    {turn.response.recommendedTemplates &&
                    turn.response.recommendedTemplates.length > 0 ? (
                      <div className="flex flex-col gap-3">
                        <div className="flex items-center justify-between">
                          <span className="text-xs font-medium text-muted-foreground">
                            Recommended Templates
                          </span>
                          <Button
                            variant={BUTTON_VARIANT.GHOST}
                            size={BUTTON_SIZE.SM}
                            onClick={onNavigateToTemplates}
                          >
                            <span>Browse Library</span>
                            <ArrowRightIcon size={13} />
                          </Button>
                        </div>
                        <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
                          {turn.response.recommendedTemplates.map(
                            (template) => (
                              <TemplateCard
                                key={template.id}
                                template={template}
                                compact
                                onAskCopilot={(nextPrompt) =>
                                  void submitPrompt(nextPrompt)
                                }
                              />
                            ),
                          )}
                        </div>
                      </div>
                    ) : null}

                    {turn.response.suggestedFollowUps.length > 0 ? (
                      <div className="flex flex-wrap items-center gap-1.5 border-t border-subtle pt-3">
                        {turn.response.suggestedFollowUps.map((followUp) => (
                          <button
                            key={followUp}
                            type="button"
                            onClick={() => void submitPrompt(followUp)}
                            className="cursor-pointer rounded-full border border-subtle bg-background px-3 py-1 text-xs text-muted-foreground transition-colors hover:border-strong hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
                          >
                            {followUp}
                          </button>
                        ))}
                      </div>
                    ) : null}
                  </div>
                ) : null}
              </div>
            );
          })}
          <div ref={bottomRef} />
        </div>
      )}

      <div className="sticky bottom-4 flex flex-col gap-2">
        {hasConversation && showDropzoneInThread ? (
          <DocumentDropzone
            disabled={submitting}
            onIngestDocument={handleIngestDocument}
            onError={(message) =>
              onNotify("Invalid document", message, TOAST_TONE.ERROR)
            }
          />
        ) : null}

        <form
          onSubmit={handleFormSubmit}
          className="atelier-composer rounded-2xl border border-strong bg-elevated/95 p-3 backdrop-blur-md"
        >
          <textarea
            ref={textareaRef}
            rows={2}
            value={promptInput}
            onChange={(event) => setPromptInput(event.target.value)}
            onKeyDown={handleTextareaKeyDown}
            placeholder="Ask Copilot to draft a journal entry, analyze the trial balance, or add notes for an uploaded document..."
            aria-label="Ask AI Accounting Copilot"
            className="w-full resize-none bg-transparent px-2 py-1 text-sm text-foreground placeholder:text-faint focus:outline-none"
          />

          <div className="mt-2 flex flex-wrap items-center justify-between gap-2 border-t border-subtle pt-2.5">
            <div className="flex items-center gap-2 text-[11px] text-faint">
              <Button
                variant={BUTTON_VARIANT.GHOST}
                size={BUTTON_SIZE.SM}
                onClick={() => setShowDropzoneInThread((prev) => !prev)}
                className="h-7 px-2 text-xs"
              >
                <UploadIcon size={13} />
                <span>
                  {showDropzoneInThread ? "Hide Dropzone" : "Ingest Document"}
                </span>
              </Button>
              <span className="hidden sm:inline">·</span>
              <span className="hidden rounded-md border border-subtle bg-background px-1.5 py-0.5 font-mono sm:inline">
                Enter
              </span>
              <span className="hidden sm:inline">to send</span>
            </div>

            <Button
              type="submit"
              variant={BUTTON_VARIANT.AI}
              size={BUTTON_SIZE.SM}
              disabled={submitting || promptInput.trim().length === 0}
            >
              <SendIcon size={13} />
              <span>{submitting ? "Thinking..." : "Send"}</span>
            </Button>
          </div>
        </form>
      </div>
    </section>
  );
}
