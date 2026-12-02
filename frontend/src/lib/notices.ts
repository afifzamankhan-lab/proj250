// SUST CSE Portal - Notice Board API client (Afif Zaman Khan - Day 6)
import { API_BASE, ApiError, authFetch } from "@/lib/api";

export interface Notice {
  id: string;
  title: string;
  content: string;
  category: string;
  target_batch: string; // "2021".."2025" or "all"
  is_urgent: boolean;
  author_name: string;
  author_reg_no?: string;
  author_role: string;
  created_at: string;
}

export interface NoticePermissions {
  can_post: boolean;
  is_cr: boolean;
  allowed_batches: string[];
}

export const NOTICE_CATEGORIES = ["Academic", "Exam", "Class", "Event", "General"];

async function readJson<T>(res: Response, fallback: string): Promise<T> {
  const json = await res.json().catch(() => null);
  if (!res.ok || !json?.success) {
    throw new ApiError(res.status, json?.message || fallback);
  }
  return json.data as T;
}

export async function fetchNotices(): Promise<Notice[]> {
  const res = await authFetch(`${API_BASE}/notices`);
  return readJson<Notice[]>(res, "Could not load notices");
}

export async function fetchNoticePermissions(): Promise<NoticePermissions> {
  try {
    const res = await authFetch(`${API_BASE}/notices/permissions`);
    return await readJson<NoticePermissions>(res, "Could not load permissions");
  } catch {
    return { can_post: false, is_cr: false, allowed_batches: [] };
  }
}

export async function createNotice(input: {
  title: string;
  content: string;
  category: string;
  target_batch: string;
  is_urgent: boolean;
}): Promise<Notice> {
  const res = await authFetch(`${API_BASE}/notices`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  });
  return readJson<Notice>(res, "Could not publish notice");
}

export async function deleteNotice(id: string): Promise<void> {
  const res = await authFetch(`${API_BASE}/notices/${encodeURIComponent(id)}`, { method: "DELETE" });
  await readJson<null>(res, "Could not delete notice");
}
