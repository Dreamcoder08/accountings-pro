import { apiRequest } from "@/shared/lib/api-client";
import {
  EXCEPTION_FILTERS,
  type AccountingException,
  type AccountingExceptionListResponse,
  type ExceptionAction,
  type ExceptionFilter,
  type ResolveExceptionRequest,
} from "@/modules/exceptions/model/exception";

export async function fetchExceptions(
  status: ExceptionFilter = EXCEPTION_FILTERS.ALL,
): Promise<AccountingException[]> {
  const query =
    status === EXCEPTION_FILTERS.ALL
      ? ""
      : `?status=${encodeURIComponent(status)}`;
  const data = await apiRequest<AccountingExceptionListResponse>(
    `/api/v1/exceptions${query}`,
  );
  return data.items;
}

export async function resolveException(
  id: string,
  action: ExceptionAction,
  note?: string,
): Promise<AccountingException> {
  const trimmedNote = note?.trim();
  const payload: ResolveExceptionRequest =
    trimmedNote && trimmedNote.length > 0
      ? { action, note: trimmedNote }
      : { action };
  return apiRequest<AccountingException>(
    `/api/v1/exceptions/${encodeURIComponent(id)}/resolve`,
    {
      method: "POST",
      body: JSON.stringify(payload),
    },
  );
}
