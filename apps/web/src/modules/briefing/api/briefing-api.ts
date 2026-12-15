import { apiRequest } from "@/shared/lib/api-client";
import type { ExecutiveBriefing } from "@/modules/briefing/model/briefing";

export async function fetchExecutiveBriefing(): Promise<ExecutiveBriefing> {
  return apiRequest<ExecutiveBriefing>("/api/v1/briefing");
}
