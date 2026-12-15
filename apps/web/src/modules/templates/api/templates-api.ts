import { apiRequest } from "@/shared/lib/api-client";
import type {
  CreateTemplateRequest,
  Template,
  TemplateCategory,
  TemplateListResponse,
  UpdateTemplateRequest,
} from "@/modules/templates/model/template";

export async function fetchTemplates(
  category?: TemplateCategory,
): Promise<Template[]> {
  const query = category ? `?category=${encodeURIComponent(category)}` : "";
  const data = await apiRequest<TemplateListResponse>(
    `/api/v1/templates${query}`,
  );
  return data.items;
}

export async function fetchTemplateById(id: string): Promise<Template> {
  return apiRequest<Template>(`/api/v1/templates/${encodeURIComponent(id)}`);
}

export async function createTemplate(
  payload: CreateTemplateRequest,
): Promise<Template> {
  return apiRequest<Template>("/api/v1/templates", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function updateTemplate(
  id: string,
  payload: UpdateTemplateRequest,
): Promise<Template> {
  return apiRequest<Template>(`/api/v1/templates/${encodeURIComponent(id)}`, {
    method: "PUT",
    body: JSON.stringify(payload),
  });
}

export async function deleteTemplate(id: string): Promise<void> {
  await apiRequest<void>(`/api/v1/templates/${encodeURIComponent(id)}`, {
    method: "DELETE",
  });
}
