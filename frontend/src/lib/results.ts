// SUST CSE Portal - published results and my own result notes (Afif Zaman Khan, 2023331020)
import { API_BASE, ApiError, authFetch } from "@/lib/api";

export interface PublishedResult {
  id: string;
  batch: string;
  title: string;
  pdf_url: string;
  published_by: string;
  published_at: string;
}

export interface NoteRow {
  semester: string;
  course: string;
  grade: string;
}

export interface ResultNotes {
  cgpa: string;
  rows: NoteRow[];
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

export async function fetchResults(): Promise<PublishedResult[]> {
  return (await call<PublishedResult[]>("/results")).data ?? [];
}

export async function publishResult(batch: string, title: string, pdfUrl: string): Promise<string> {
  return (await call<PublishedResult>("/results", "POST", { batch, title, pdf_url: pdfUrl })).message;
}

export async function deleteResult(id: string): Promise<string> {
  return (await call<null>(`/results/${encodeURIComponent(id)}`, "DELETE")).message;
}

export async function fetchMyNotes(): Promise<ResultNotes> {
  const n = (await call<ResultNotes>("/results/my-notes")).data;
  return { cgpa: n?.cgpa ?? "", rows: n?.rows ?? [] };
}

export async function saveMyNotes(notes: ResultNotes): Promise<ResultNotes> {
  return (await call<ResultNotes>("/results/my-notes", "PUT", notes)).data;
}

// Only https links are opened (the server checks the same).
export function safePdfLink(url: string): string | null {
  try {
    return new URL(url).protocol === "https:" ? url : null;
  } catch {
    return null;
  }
}
