import { apiRequest } from "@/shared/lib/api-client";
import type {
  CopilotAssistRequest,
  CopilotAssistResponse,
} from "@/modules/copilot/model/copilot";

export async function requestCopilotAssist(
  prompt: string,
): Promise<CopilotAssistResponse> {
  const payload: CopilotAssistRequest = { prompt };
  return apiRequest<CopilotAssistResponse>("/api/v1/copilot/assist", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}
