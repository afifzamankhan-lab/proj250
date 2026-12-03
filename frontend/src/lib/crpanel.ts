// SUST CSE Portal - CR Panel API client: lab booking + discussion (Usama - Day 7)
import { API_BASE, ApiError, authFetch } from "@/lib/api";

export interface Lab {
  id: string;
  name: string;
}

export interface LabBooking {
  id: string;
  lab_id: string;
  date: string;
  start: string;
  end: string;
  batch: string;
  course_code: string;
  purpose: string;
  booked_by_name: string;
  booked_by_reg: string;
  booked_by_role: string;
  created_at: string;
}

export interface DaySchedule {
  date: string;
  labs: Lab[];
  bookings: LabBooking[];
  free: Record<string, { start: string; end: string }[]>;
}

export interface LabPermissions {
  can_book: boolean;
  is_cr: boolean;
  allowed_batches: string[];
}

export interface Channel {
  id: string;
  name: string;
  description: string;
}

export interface ChatMessage {
  id: string;
  channel_id: string;
  body: string;
  author_name: string;
  author_role: string;
  author_reg: string;
  is_cr: boolean;
  created_at: string;
}

// LabConflictError carries the booking that already holds the slot (HTTP 409).
export class LabConflictError extends ApiError {
  booking: LabBooking | null;
  constructor(message: string, booking: LabBooking | null) {
    super(409, message);
    this.booking = booking;
  }
}

async function readJson<T>(res: Response, fallback: string): Promise<T> {
  const json = await res.json().catch(() => null);
  if (res.status === 409) {
    throw new LabConflictError(json?.message || "That slot is already booked", json?.errors ?? null);
  }
  if (!res.ok || !json?.success) {
    throw new ApiError(res.status, json?.message || fallback);
  }
  return json.data as T;
}

const enc = encodeURIComponent;

export async function fetchLabDay(date: string): Promise<DaySchedule> {
  return readJson(await authFetch(`${API_BASE}/labs?date=${enc(date)}`), "Could not load the lab schedule");
}

export async function fetchLabPermissions(): Promise<LabPermissions> {
  try {
    return await readJson(await authFetch(`${API_BASE}/labs/permissions`), "Could not load permissions");
  } catch {
    return { can_book: false, is_cr: false, allowed_batches: [] };
  }
}

export async function bookLab(input: {
  lab_id: string;
  date: string;
  start: string;
  end: string;
  course_code: string;
  purpose: string;
  batch: string;
}): Promise<LabBooking> {
  const res = await authFetch(`${API_BASE}/labs/bookings`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  });
  return readJson(res, "Could not book the lab");
}

export async function cancelLabBooking(id: string): Promise<void> {
  await readJson(await authFetch(`${API_BASE}/labs/bookings/${enc(id)}`, { method: "DELETE" }), "Could not cancel");
}

export async function fetchChannels(): Promise<{ channels: Channel[]; is_cr: boolean }> {
  return readJson(await authFetch(`${API_BASE}/discussion/channels`), "Could not load channels");
}

export async function fetchMessages(channel: string): Promise<ChatMessage[]> {
  return readJson(await authFetch(`${API_BASE}/discussion/channels/${enc(channel)}/messages`), "Could not load messages");
}

export async function sendMessage(channel: string, body: string): Promise<ChatMessage> {
  const res = await authFetch(`${API_BASE}/discussion/channels/${enc(channel)}/messages`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ body }),
  });
  return readJson(res, "Could not send the message");
}

export async function deleteMessage(id: string): Promise<void> {
  await readJson(await authFetch(`${API_BASE}/discussion/messages/${enc(id)}`, { method: "DELETE" }), "Could not delete");
}

// Lab hours shown on the timeline (same as the Go backend: 08:00 - 18:00)
export const OPEN_MIN = 8 * 60;
export const CLOSE_MIN = 18 * 60;

export function toMin(hhmm: string): number {
  const [h, m] = hhmm.split(":").map(Number);
  return h * 60 + m;
}

export function halfHourOptions(from = OPEN_MIN, to = CLOSE_MIN): string[] {
  const out: string[] = [];
  for (let m = from; m <= to; m += 30) {
    out.push(`${String(Math.floor(m / 60)).padStart(2, "0")}:${String(m % 60).padStart(2, "0")}`);
  }
  return out;
}

export function bdToday(): string {
  return new Date(Date.now() + 6 * 3600 * 1000).toISOString().slice(0, 10);
}

export function addDays(iso: string, n: number): string {
  const d = new Date(iso + "T00:00:00Z");
  d.setUTCDate(d.getUTCDate() + n);
  return d.toISOString().slice(0, 10);
}
