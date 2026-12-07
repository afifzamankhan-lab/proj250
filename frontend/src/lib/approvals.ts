// SUST CSE Portal - notun student er CR approval (Afif Zaman Khan, 2023331020)
import { API_BASE, ApiError, AuthUser, authFetch } from "@/lib/api";

export interface PendingList {
  can_approve: boolean;
  students: AuthUser[];
}

async function call<T>(path: string, method = "GET"): Promise<{ message: string; data: T }> {
  let res: Response;
  try {
    res = await authFetch(`${API_BASE}${path}`, { method });
  } catch {
    throw new ApiError(0, "Cannot reach the server. Please check your connection and try again.");
  }
  const json = await res.json().catch(() => null);
  if (!res.ok || !json?.success) {
    throw new ApiError(res.status, json?.message || "Request failed");
  }
  return { message: json.message as string, data: json.data as T };
}

export async function fetchPendingStudents(): Promise<PendingList> {
  return (await call<PendingList>("/approvals")).data;
}

export async function approveStudent(id: string): Promise<string> {
  return (await call<null>(`/approvals/${encodeURIComponent(id)}/approve`, "POST")).message;
}

export async function rejectStudent(id: string): Promise<string> {
  return (await call<null>(`/approvals/${encodeURIComponent(id)}/reject`, "POST")).message;
}
