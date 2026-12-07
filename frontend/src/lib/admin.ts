// SUST CSE Portal - Admin Panel er API client (Afif Zaman Khan, Day 8)
import { API_BASE, ApiError, authFetch } from "@/lib/api";

export interface AdminOverview {
  total_users: number;
  by_role: Record<string, number>;
  students_by_batch: Record<string, number>;
  locked_accounts: number;
}

export interface AdminUser {
  id: string;
  email: string;
  role: string;
  name: string;
  reg_no?: string;
  batch?: string;
  locked: boolean;
  failed_attempts: number;
  created_at: string;
}

async function readJson<T>(res: Response, fallback: string): Promise<T> {
  const json = await res.json().catch(() => null);
  if (!res.ok || !json?.success) {
    throw new ApiError(res.status, json?.message || fallback);
  }
  return json.data as T;
}

const A = `${API_BASE}/admin`;

export async function fetchAdminOverview(): Promise<AdminOverview> {
  return readJson(await authFetch(`${A}/overview`), "Could not load the overview");
}

export async function fetchAdminUsers(filter: { role?: string; batch?: string; q?: string }): Promise<AdminUser[]> {
  const params = new URLSearchParams();
  if (filter.role) params.set("role", filter.role);
  if (filter.batch) params.set("batch", filter.batch);
  if (filter.q) params.set("q", filter.q);
  return readJson(await authFetch(`${A}/users?${params.toString()}`), "Could not load users");
}

export async function unlockUser(userId: string): Promise<void> {
  await readJson(
    await authFetch(`${A}/users/${encodeURIComponent(userId)}/unlock`, { method: "POST" }),
    "Could not unlock the account"
  );
}
