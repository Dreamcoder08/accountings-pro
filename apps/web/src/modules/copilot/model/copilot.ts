import type {
  EntryProvenance,
  ValidateLedgerRequest,
} from "@/modules/ledger/model/ledger";
import type { Template } from "@/modules/templates/model/template";

export const COPILOT_INTENTS = {
  DRAFT_ENTRY: "draft_entry",
  RECOMMEND_TEMPLATES: "recommend_templates",
  ANALYZE_LEDGER: "analyze_ledger",
  INGEST_DOCUMENT: "ingest_document",
  GENERAL: "general",
} as const;

export type CopilotIntent =
  (typeof COPILOT_INTENTS)[keyof typeof COPILOT_INTENTS];

export const COPILOT_INTENT_LABELS: Record<CopilotIntent, string> = {
  [COPILOT_INTENTS.DRAFT_ENTRY]: "Journal Entry Draft",
  [COPILOT_INTENTS.RECOMMEND_TEMPLATES]: "Template Match",
  [COPILOT_INTENTS.ANALYZE_LEDGER]: "Ledger Analysis",
  [COPILOT_INTENTS.INGEST_DOCUMENT]: "Document Ingestion",
  [COPILOT_INTENTS.GENERAL]: "Accounting Advisory",
};

export interface CopilotAssistRequest {
  prompt: string;
}

export interface CopilotIngestRequest {
  fileName: string;
  mimeType?: string;
  content: string;
  notes?: string;
}

export interface CopilotAssistResponse {
  id: string;
  intent: CopilotIntent;
  summary: string;
  reasoning: string[];
  engine: string;
  confidence: number;
  provenance?: EntryProvenance;
  draftEntry?: ValidateLedgerRequest;
  recommendedTemplates?: Template[];
  suggestedFollowUps: string[];
  createdAt: string;
}

export interface CopilotDocumentMeta {
  fileName: string;
  mimeType?: string;
}

export interface CopilotTurn {
  id: string;
  prompt: string;
  document?: CopilotDocumentMeta;
  response: CopilotAssistResponse | null;
  error: string | null;
  pending: boolean;
}
