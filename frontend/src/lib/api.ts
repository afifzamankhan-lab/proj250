// SUST CSE Portal - API client (Afif Zaman Khan, Day 2)
// Go backend (port 8080) er jonno fetch wrapper, bhul holeo shamlay

export const API_BASE =
  process.env.NEXT_PUBLIC_API_URL ||
  (typeof window !== "undefined" && window.location.hostname !== "localhost"
    ? "/api/v1"
    : "http://localhost:8080/api/v1");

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

export interface LiveRoomConflict {
  hasConflict: boolean;
  room: string;
  dayName: string;
  timeSpan: string;
  message: string;
}

// --- AUTH (JWT) ---
// access token (15 minute) SHUDHU memory te thake (ekta JS variable).
// refresh token sessionStorage eo copy kori, tai page refresh e
// user login thake. sessionStorage shudhu ei tab er, tab bondho korle muche
// jay (localStorage er moto na), ar refresh token ekbar i chole:
// server protita refresh e bodle dey ar logout e batil kore.
// password nije browser e kothao save hoy na.

export interface StudentProfileData {
  student_id: string;
  reg_no: string;
  full_name: string;
  batch?: string;
  batch_label?: string;
  session?: string;
  section?: string;
  semester_number?: number;
  current_semester: string;
  department?: string;
  hall_name?: string;
  phone?: string;
  auth_provider?: string;
}

export interface AuthUser {
  id: string;
  email: string;
  role: string;
  student?: StudentProfileData;
  // Day 7 (Afif): teacher account
  teacher?: { teacher_id?: string; teacher_code?: string; full_name?: string; designation?: string };
  pending?: boolean; // CR approval er opekkhay (Afif)
  created_at?: string;
}

interface AuthResult {
  user: AuthUser;
  access_token: string;
  refresh_token: string;
  expires_at: string;
}

export interface GoogleConfigResponse {
  enabled: boolean;
  client_id: string;
  sandbox_mode: boolean;
}

export interface GoogleLoginStepResult {
  needs_registration_number?: boolean;
  pending_token?: string;
  google_email?: string;
  google_name?: string;
  user?: AuthUser;
}

let accessToken: string | null = null;
let refreshToken: string | null = null;
const SESSION_KEY = "sust-session";

function storeTokens(data: AuthResult): AuthUser {
  accessToken = data.access_token;
  refreshToken = data.refresh_token;
  try {
    sessionStorage.setItem(SESSION_KEY, data.refresh_token);
  } catch {
    /* private mode: page refresh na kora porjonto login chole */
  }
  return data.user;
}

function clearTokens() {
  accessToken = null;
  refreshToken = null;
  try {
    sessionStorage.removeItem(SESSION_KEY);
  } catch {
    /* kichu save nai */
  }
}

// refreshOnce: refresh token diye notun pair ane. ek shathe onek request
// 401 pete pare; sobai EKTA refresh call er jonno opekkha kore, karon
// refresh token ekbar i chole, ditiyo call reject hoto.
let refreshing: Promise<AuthUser> | null = null;
function refreshOnce(): Promise<AuthUser> {
  if (!refreshing) {
    refreshing = postAuth("refresh", { refresh_token: refreshToken }).finally(() => {
      refreshing = null;
    });
  }
  return refreshing;
}

const wait = (ms: number) => new Promise(r => setTimeout(r, ms));

// restoreSession: page load e ekbar call hoy. refresh er age ei tab login
// thakle save kora refresh token diye notun pair ane ar user ferot dey;
// noyto null. shudhu 401 (token asholei batil) hole tab logout hoy.
// server busy (429), cold start (5xx) ba net na thakle abar try kore,
// token rekhe dey jate porer refresh e abar try kora jay.
// promise ta share kora, tai React effect duibar chalaleo (dev mode) somossa nai.
let restoring: Promise<AuthUser | null> | null = null;
export function restoreSession(): Promise<AuthUser | null> {
  if (!restoring) {
    restoring = (async () => {
      try {
        refreshToken = sessionStorage.getItem(SESSION_KEY);
      } catch {
        return null;
      }
      if (!refreshToken) return null;
      for (let attempt = 1; attempt <= 4; attempt++) {
        try {
          return await refreshOnce();
        } catch (err) {
          if (err instanceof ApiError && err.status === 401) {
            clearTokens();
            return null;
          }
          await wait(1500 * attempt);
        }
      }
      return null;
    })();
  }
  return restoring;
}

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
    throw new ApiError(0, "Cannot reach the server. Please check your connection and try again.");
  }
  const json = await res.json().catch(() => null);
  if (!res.ok || !json?.success) {
    throw new ApiError(res.status, json?.message || "Request failed");
  }
  return storeTokens(json.data as AuthResult);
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
  otp?: string;
  email_token?: string;
}): Promise<{ pending: boolean; message: string; user?: AuthUser }> {
  // Afif: notun student CR approve na kora porjonto "pending", tai ekhono token nai.
  return (async () => {
    let res: Response;
    try {
      res = await fetch(`${API_BASE}/auth/signup`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(input),
      });
    } catch {
      throw new ApiError(0, "Cannot reach the server. Please check your connection and try again.");
    }
    const json = await res.json().catch(() => null);
    if (!res.ok || !json?.success) {
      throw new ApiError(res.status, json?.message || "Request failed");
    }
    if (json.data?.pending) {
      return { pending: true, message: json.message as string };
    }
    return { pending: false, message: json.message as string, user: storeTokens(json.data as AuthResult) };
  })();
}

export async function fetchGoogleConfig(): Promise<GoogleConfigResponse> {
  try {
    const res = await fetch(`${API_BASE}/auth/google/config`, { cache: "no-store" });
    const json = await res.json().catch(() => null);
    if (res.ok && json?.success && json.data) {
      return json.data as GoogleConfigResponse;
    }
  } catch {
    /* bad */
  }
  const envClient = process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID || "";
  return { enabled: Boolean(envClient), client_id: envClient, sandbox_mode: !envClient };
}

export async function googleLoginRequest(payload: {
  id_token?: string;
  pending_token?: string;
  reg_no?: string;
  demo_email?: string;
  demo_name?: string;
}): Promise<GoogleLoginStepResult> {
  let res: Response;
  try {
    res = await fetch(`${API_BASE}/auth/google`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
  } catch {
    throw new ApiError(0, "Cannot reach the server. Please check your connection and try again.");
  }
  const json = await res.json().catch(() => null);
  if (!res.ok || !json?.success) {
    throw new ApiError(res.status, json?.message || "Google sign-in failed");
  }
  const data = json.data as {
    needs_registration_number?: boolean;
    pending_token?: string;
    google_email?: string;
    google_name?: string;
    login?: AuthResult;
  };
  if (data.needs_registration_number) {
    return {
      needs_registration_number: true,
      pending_token: data.pending_token,
      google_email: data.google_email,
      google_name: data.google_name,
    };
  }
  if (!data.login) {
    throw new ApiError(500, "Unexpected Google auth response");
  }
  return { user: storeTokens(data.login) };
}

export async function updateProfileRequest(input: {
  full_name: string;
  phone: string;
  hall_name: string;
}): Promise<AuthUser> {
  const res = await authFetch(`${API_BASE}/auth/profile`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  });
  const json = await res.json().catch(() => null);
  if (!res.ok || !json?.success) {
    throw new ApiError(res.status, json?.message || "Failed to update profile");
  }
  return json.data as AuthUser;
}

export async function fetchStudentsDirectory(batch?: string): Promise<AuthUser[]> {
  try {
    const q = batch ? `?batch=${encodeURIComponent(batch)}` : "";
    const res = await authFetch(`${API_BASE}/auth/students${q}`);
    if (!res.ok) return [];
    const json: ApiResponse<AuthUser[]> = await res.json();
    return json.data || [];
  } catch {
    return [];
  }
}

export async function logoutRequest(): Promise<void> {
  const rt = refreshToken;
  clearTokens();
  restoring = null;
  if (!rt) return;
  try {
    await fetch(`${API_BASE}/auth/logout`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ refresh_token: rt }),
    });
  } catch {
    /* local e age thekei logout */
  }
}

// authFetch: "Authorization: Bearer <token>" jog kore. 15 minute er access token
// shesh hole (401) refresh token diye ekbar notun pair ane ar abar try kore.
export async function authFetch(url: string, init: RequestInit = {}): Promise<Response> {
  const withAuth = (): RequestInit => ({
    ...init,
    cache: "no-store",
    headers: { ...(init.headers || {}), ...(accessToken ? { Authorization: `Bearer ${accessToken}` } : {}) },
  });

  let res = await fetch(url, withAuth());
  if (res.status === 401 && refreshToken) {
    try {
      await refreshOnce();
      res = await fetch(url, withAuth());
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) clearTokens(); // asholei logout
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
