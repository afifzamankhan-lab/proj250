// SUST CSE Portal - Teacher Panel & "My Class" API client (Afif Zaman Khan - Day 7)
import { API_BASE, ApiError, authFetch } from "@/lib/api";

export interface Offering {
  id: string;
  course_code: string;
  course_title: string;
  batch: string;
  kind: "theory" | "lab";
  teacher_name: string;
}

export interface ClassPost {
  id: string;
  offering_id: string;
  course_code: string;
  course_title: string;
  kind: string;
  title: string;
  details: string;
  due_date: string;
  author_name: string;
  created_at: string;
}

export interface TeacherHome {
  teacher_name: string;
  offerings: Offering[];
  post_kinds: string[];
  edit_window: number;
}

export interface RosterEntry {
  reg_no: string;
  name: string;
  present: boolean;
}

export interface RosterView {
  offering: Offering;
  date: string;
  already_marked: boolean;
  students: RosterEntry[];
  removed: RosterEntry[]; // Afif: removed by the teacher (did not register for the course)
}

export interface MarkResult {
  date: string;
  present_count: number;
  absent_count: number;
  updated: boolean;
}

export interface StudentStat {
  reg_no: string;
  name: string;
  attended: number;
  held: number;
  percentage: number;
  status: string;
}

export interface AttendanceReport {
  offering: Offering;
  classes_held: number;
  session_dates: string[];
  at_risk: number;
  students: StudentStat[];
  posts: ClassPost[];
}

export interface CourseSummary {
  offering: Offering;
  held: number;
  attended: number;
  percentage: number;
  status: string;
  safe_bunks: number;
  needed_to_pass: number;
  recent: { date: string; present: boolean }[];
}

export interface StudentOverview {
  reg_no: string;
  batch: string;
  overall_percentage: number;
  overall_status: string;
  courses: CourseSummary[];
  posts: ClassPost[];
}

async function readJson<T>(res: Response, fallback: string): Promise<T> {
  const json = await res.json().catch(() => null);
  if (!res.ok || !json?.success) {
    throw new ApiError(res.status, json?.message || fallback);
  }
  return json.data as T;
}

const T = `${API_BASE}/classroom/teacher`;
const id = encodeURIComponent;

export async function fetchTeacherHome(): Promise<TeacherHome> {
  return readJson(await authFetch(`${T}/offerings`), "Could not load your courses");
}

export async function fetchRoster(offeringId: string, date: string): Promise<RosterView> {
  return readJson(await authFetch(`${T}/offerings/${id(offeringId)}/roster?date=${id(date)}`), "Could not load the class list");
}

export async function saveAttendance(offeringId: string, date: string, present: string[]): Promise<MarkResult> {
  const res = await authFetch(`${T}/offerings/${id(offeringId)}/attendance`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ date, present }),
  });
  return readJson(res, "Could not save attendance");
}

// Afif: remove a student who did not register for this course, or add them back.
export async function setStudentRemoved(offeringId: string, regNo: string, removed: boolean): Promise<void> {
  const action = removed ? "remove" : "restore";
  const res = await authFetch(`${T}/offerings/${id(offeringId)}/students/${id(regNo)}/${action}`, { method: "POST" });
  await readJson(res, "Could not change the class list");
}

export async function fetchReport(offeringId: string): Promise<AttendanceReport> {
  return readJson(await authFetch(`${T}/offerings/${id(offeringId)}/report`), "Could not load the report");
}

export async function pushClassPost(
  offeringId: string,
  input: { kind: string; title: string; details: string; due_date: string }
): Promise<ClassPost> {
  const res = await authFetch(`${T}/offerings/${id(offeringId)}/posts`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  });
  return readJson(res, "Could not push the update");
}

export async function deleteClassPost(postId: string): Promise<void> {
  await readJson(await authFetch(`${T}/posts/${id(postId)}`, { method: "DELETE" }), "Could not delete the update");
}

export async function fetchMyClass(): Promise<StudentOverview> {
  return readJson(await authFetch(`${API_BASE}/classroom/me`), "Could not load your attendance");
}

// Shared helpers for both panels
export function todayISO(): string {
  // Bangladesh date (UTC+6), the same day the Go server uses.
  return new Date(Date.now() + 6 * 3600 * 1000).toISOString().slice(0, 10);
}

export const STATUS_STYLE: Record<string, { label: string; bg: string; border: string; text: string }> = {
  COLLEGIATE: { label: "Collegiate (≥75%)", bg: "#fafafa", border: "#d4d4d4", text: "#111111" },
  NON_COLLEGIATE: { label: "Non-collegiate (60–75%)", bg: "#fafafa", border: "#e5e5e5", text: "#111111" },
  DIS_COLLEGIATE: { label: "Dis-collegiate (<60%)", bg: "#f2f2f2", border: "#111111", text: "#111111" },
  NO_CLASSES_YET: { label: "No classes yet", bg: "#fafafa", border: "#d4d4d4", text: "#525252" },
};

export const KIND_ICON: Record<string, string> = {
  Assignment: "",
  "Class Test": "",
  Quiz: "",
  "Lab Practical": "",
  Viva: "",
  Presentation: "",
  "Lab Report": "",
};

export function prettyDate(iso: string): string {
  if (!iso) return "";
  return new Date(iso + "T00:00:00").toLocaleDateString("en-GB", { weekday: "short", day: "numeric", month: "short" });
}

export function daysLeft(iso: string): number {
  const ms = new Date(iso + "T00:00:00").getTime() - new Date(todayISO() + "T00:00:00").getTime();
  return Math.round(ms / 86400000);
}
