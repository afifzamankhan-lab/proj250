// SUST CSE Portal - API Client (Afif Zaman Khan - Day 2 Integration)
// High-performance, fault-tolerant fetch wrapper for Go backend (Port 8080)

const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1";

export interface ApiResponse<T> {
  success: boolean;
  message: string;
  data: T;
}

export interface LiveRoutinePeriod {
  time: string;
  endTime: string;
  course: string;
  courseCode: string;
  room: string;
  teacher: string;
  type: "theory" | "lab";
  periods: string;
  startMin: number;
  endMin: number;
}

export interface LiveDayRoutine {
  section: string;
  day: string;
  dayNum: number;
  classes: LiveRoutinePeriod[];
  total: number;
}

export interface LiveCurrentClass {
  section: string;
  currentClass?: LiveRoutinePeriod;
  nextClass?: LiveRoutinePeriod;
  status: "in_class" | "break" | "day_ended" | "weekend" | "between_classes";
  checkedAt: string;
}

export interface LiveAttendanceCourse {
  courseCode: string;
  courseName: string;
  totalClasses: number;
  attended: number;
  percentage: number;
  status: "COLLEGIATE" | "NON_COLLEGIATE" | "DIS_COLLEGIATE";
  safeBunks: number;
  neededToPass: number;
}

export interface LiveAttendanceProfile {
  registrationNumber: string;
  studentName: string;
  section: string;
  semester: number;
  overallPercentage: number;
  overallStatus: "COLLEGIATE" | "NON_COLLEGIATE" | "DIS_COLLEGIATE";
  totalCourses: number;
  collegiateCount: number;
  nonCollegiateCount: number;
  disCollegiateCount: number;
  courses: LiveAttendanceCourse[];
}

export interface LiveRoomConflict {
  hasConflict: boolean;
  room: string;
  dayName: string;
  timeSpan: string;
  message: string;
}

export interface LiveCurriculumAnalytics {
  semester: string;
  session: string;
  totalCourses: number;
  theoryCourses: number;
  labCourses: number;
  totalCredits: number;
  theoryCredits: number;
  labCredits: number;
}

// ─── AUTH (JWT) ────────────────────────────────────────────────────────────────
// Tokens are kept ONLY in memory (a JS variable), not in localStorage, so they are
// not saved on disk and disappear when the tab is closed / refreshed.
// The password itself is never stored anywhere in the browser.

export interface AuthUser {
  id: string;
  email: string;
  role: string;
  student?: { student_id: string; reg_no: string; full_name: string; current_semester: string };
}

interface AuthResult {
  user: AuthUser;
  access_token: string;
  refresh_token: string;
  expires_at: string;
}

let accessToken: string | null = null;
let refreshToken: string | null = null;

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

async function postAuth(path: string, body: unknown): Promise<AuthUser> {
  let res: Response;
  try {
    res = await fetch(`${API_BASE}/auth/${path}`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
  } catch {
    throw new ApiError(0, "Cannot reach the server. Is the Go backend running on port 8080?");
  }
  const json = await res.json().catch(() => null);
  if (!res.ok || !json?.success) {
    throw new ApiError(res.status, json?.message || "Request failed");
  }
  const data = json.data as AuthResult;
  accessToken = data.access_token;
  refreshToken = data.refresh_token;
  return data.user;
}

export function loginRequest(login: string, password: string): Promise<AuthUser> {
  return postAuth("login", { login, password });
}

export function signupRequest(input: {
  reg_no: string;
  full_name: string;
  email: string;
  password: string;
  confirm_password: string;
}): Promise<AuthUser> {
  return postAuth("signup", input);
}

export async function logoutRequest(): Promise<void> {
  const rt = refreshToken;
  accessToken = null;
  refreshToken = null;
  if (!rt) return;
  try {
    await fetch(`${API_BASE}/auth/logout`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ refresh_token: rt }),
    });
  } catch {
    /* already logged out locally */
  }
}

// authFetch adds "Authorization: Bearer <token>". If the 15-minute access token
// has expired (401), it uses the refresh token once to get a new pair and retries.
async function authFetch(url: string, init: RequestInit = {}): Promise<Response> {
  const withAuth = (): RequestInit => ({
    ...init,
    cache: "no-store",
    headers: { ...(init.headers || {}), ...(accessToken ? { Authorization: `Bearer ${accessToken}` } : {}) },
  });

  let res = await fetch(url, withAuth());
  if (res.status === 401 && refreshToken) {
    try {
      await postAuth("refresh", { refresh_token: refreshToken });
      res = await fetch(url, withAuth());
    } catch {
      accessToken = null;
      refreshToken = null;
    }
  }
  return res;
}

export async function checkBackendHealth(): Promise<boolean> {
  try {
    const res = await fetch(`${API_BASE}/health`, { cache: "no-store" });
    if (!res.ok) return false;
    const json: ApiResponse<unknown> = await res.json();
    return json.success === true;
  } catch {
    return false;
  }
}

export async function fetchLiveDayRoutine(section: string = "B", day: number = 0): Promise<LiveDayRoutine | null> {
  try {
    const res = await fetch(`${API_BASE}/routines?section=${section}&day=${day}`, { cache: "no-store" });
    if (!res.ok) return null;
    const json: ApiResponse<LiveDayRoutine> = await res.json();
    return json.data;
  } catch {
    return null;
  }
}

export async function fetchLiveCurrentClass(section: string = "B"): Promise<LiveCurrentClass | null> {
  try {
    const res = await fetch(`${API_BASE}/routines/current?section=${section}`, { cache: "no-store" });
    if (!res.ok) return null;
    const json: ApiResponse<LiveCurrentClass> = await res.json();
    return json.data;
  } catch {
    return null;
  }
}

// The backend reads the student's reg no from the JWT, so we don't send it.
export async function fetchLiveAttendance(): Promise<LiveAttendanceProfile | null> {
  try {
    const res = await authFetch(`${API_BASE}/attendance`);
    if (!res.ok) return null;
    const json: ApiResponse<LiveAttendanceProfile> = await res.json();
    return json.data;
  } catch {
    return null;
  }
}

export async function fetchRoomConflict(day: number, start: number, end: number, room: string): Promise<LiveRoomConflict | null> {
  try {
    const res = await fetch(`${API_BASE}/routines/check-room?day=${day}&start=${start}&end=${end}&room=${encodeURIComponent(room)}`, { cache: "no-store" });
    if (!res.ok) return null;
    const json: ApiResponse<LiveRoomConflict> = await res.json();
    return json.data;
  } catch {
    return null;
  }
}

export interface CourseAssignment {
  id: string;
  courseCode: string;
  title: string;
  description: string;
  dueDate: string;
  maxMarks: number;
  labRoom: string;
  submitted: boolean;
}

export interface SyllabusTopic {
  week: number;
  title: string;
  description: string;
  reference: string;
}

export interface CourseDetailResponse {
  course: {
    code: string;
    name: string;
    credits: number;
    teacher: string;
    teacherShort: string;
    type: "theory" | "lab";
    semester: number;
    department: string;
    prerequisites: string[];
    evaluation: {
      attendance: number;
      classTests: number;
      semesterFinal: number;
    };
  };
  teacherEmail: string;
  officeRoom: string;
  syllabus: SyllabusTopic[];
  assignments: CourseAssignment[];
}

export async function fetchCourseDetails(code: string): Promise<CourseDetailResponse | null> {
  try {
    const res = await fetch(`${API_BASE}/courses/details/${encodeURIComponent(code)}`, { cache: "no-store" });
    if (!res.ok) return null;
    const json: ApiResponse<CourseDetailResponse> = await res.json();
    return json.data;
  } catch {
    return null;
  }
}

export async function submitLabAssignment(assignmentId: string, fileName: string): Promise<boolean> {
  try {
    const res = await authFetch(`${API_BASE}/courses/assignments/submit`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ assignmentId, fileName }),
    });
    return res.ok;
  } catch {
    return false;
  }
}
