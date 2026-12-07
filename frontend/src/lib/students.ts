// SUST CSE Portal - CR batch er student add kore (Afif Zaman Khan, 2023331020)
import { API_BASE, ApiError, authFetch } from "@/lib/api";

export interface BatchStudent {
  reg_no: string;
  name: string;
  activated: boolean; // student "Forgot password" diye password set na kora porjonto false
}

async function call<T>(path: string, method = "GET", body?: unknown): Promise<{ message: string; data: T }> {
  let res: Response;
  try {
    res = await authFetch(`${API_BASE}${path}`, {
      method,
      headers: body ? { "Content-Type": "application/json" } : undefined,
      body: body ? JSON.stringify(body) : undefined,
    });
  } catch {
    throw new ApiError(0, "Cannot reach the server. Please check your connection and try again.");
  }
  const json = await res.json().catch(() => null);
  if (!res.ok || !json?.success) {
    throw new ApiError(res.status, json?.message || "Request failed");
  }
  return { message: json.message as string, data: json.data as T };
}

export async function fetchBatchStudents(batch = ""): Promise<{ batch: string; students: BatchStudent[] }> {
  const q = batch ? `?batch=${encodeURIComponent(batch)}` : "";
  return (await call<{ batch: string; students: BatchStudent[] }>(`/batch-students${q}`)).data;
}

export async function addBatchStudent(regNo: string, name: string): Promise<string> {
  return (await call<BatchStudent>("/batch-students", "POST", { reg_no: regNo, name })).message;
}

export async function renameBatchStudent(regNo: string, name: string): Promise<string> {
  return (await call<null>(`/batch-students/${encodeURIComponent(regNo)}`, "PUT", { name })).message;
}
