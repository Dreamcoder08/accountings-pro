import { apiRequest } from "@/shared/lib/api-client";
import type { HealthResponse } from "@/modules/workspace/model/workspace";

export async function fetchApiHealth(): Promise<HealthResponse> {
  return apiRequest<HealthResponse>("/health");
}
