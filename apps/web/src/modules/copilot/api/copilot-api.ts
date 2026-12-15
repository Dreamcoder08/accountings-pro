import { apiRequest } from "@/shared/lib/api-client";
import type {
  CopilotAssistRequest,
  CopilotAssistResponse,
  CopilotIngestRequest,
} from "@/modules/copilot/model/copilot";
import { PROVENANCE_SOURCES } from "@/modules/ledger/model/ledger";

interface RawCopilotAssistResponse
  extends Omit<CopilotAssistResponse, "reasoning" | "confidence"> {
  reasoning: string | string[];
  confidence?: number;
}

function normalizeAssistResponse(
  raw: RawCopilotAssistResponse,
): CopilotAssistResponse {
  const reasoning = Array.isArray(raw.reasoning)
    ? raw.reasoning
    : typeof raw.reasoning === "string" && raw.reasoning.trim().length > 0
      ? [raw.reasoning.trim()]
      : [];

  const confidence =
    typeof raw.confidence === "number"
      ? raw.confidence
      : raw.provenance?.confidence ?? 0.9;

  const provenance =
    raw.provenance ??
    raw.draftEntry?.provenance ?? {
      sourceType: PROVENANCE_SOURCES.COPILOT,
      confidence,
      reasoning: reasoning[0],
    };

  const draftEntry = raw.draftEntry
    ? {
        ...raw.draftEntry,
        provenance: raw.draftEntry.provenance ?? provenance,
      }
    : undefined;

  return {
    ...raw,
    reasoning,
    confidence,
    provenance,
    draftEntry,
    suggestedFollowUps: raw.suggestedFollowUps ?? [],
  };
}

export async function requestCopilotAssist(
  prompt: string,
): Promise<CopilotAssistResponse> {
  const payload: CopilotAssistRequest = { prompt };
  const raw = await apiRequest<RawCopilotAssistResponse>(
    "/api/v1/copilot/assist",
    {
      method: "POST",
      body: JSON.stringify(payload),
    },
  );
  return normalizeAssistResponse(raw);
}

export async function ingestCopilotDocument(
  payload: CopilotIngestRequest,
): Promise<CopilotAssistResponse> {
  const raw = await apiRequest<RawCopilotAssistResponse>(
    "/api/v1/copilot/ingest",
    {
      method: "POST",
      body: JSON.stringify(payload),
    },
  );
  return normalizeAssistResponse(raw);
}
