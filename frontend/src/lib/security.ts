// SUST CSE Portal - account security er API client (Usama, Day 6)
import { API_BASE, ApiError, authFetch } from "@/lib/api";

async function postJson<T>(path: string, body: unknown, withAuth = false): Promise<{ message: string; data: T }> {
  let res: Response;
  const init: RequestInit = {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  };
  try {
    res = withAuth ? await authFetch(`${API_BASE}${path}`, init) : await fetch(`${API_BASE}${path}`, init);
  } catch {
    throw new ApiError(0, "Cannot reach the server. Is the Go backend running?");
  }
  const json = await res.json().catch(() => null);
  if (!res.ok || !json?.success) {
    throw new ApiError(res.status, json?.message || "Request failed");
  }
  return { message: json.message as string, data: json.data as T };
}

// dhap 1: Go server ke 6 digit code mail korte boli. dev_otp shudhu local development e thake.
export function forgotPasswordRequest(login: string) {
  return postJson<{ expires_in_minutes: number; dev_otp?: string }>("/auth/forgot-password", { login });
}

// dhap 2: code + notun password pathai. thik hole sob purono session logout.
export function resetPasswordRequest(input: {
  login: string;
  otp: string;
  new_password: string;
  confirm_password: string;
}) {
  return postJson<null>("/auth/reset-password", input);
}

// login obosthay password bodlano (Day 1 er Go endpoint).
export function changePasswordRequest(oldPassword: string, newPassword: string) {
  return postJson<null>("/auth/change-password", { old_password: oldPassword, new_password: newPassword }, true);
}

// Go er auth.ValidatePasswordStrength er same rule, tai submit er age i user bhul dekhe.
export function passwordProblems(pw: string): string[] {
  const problems: string[] = [];
  if (pw.length < 8) problems.push("at least 8 characters");
  if (pw.length > 72) problems.push("at most 72 characters");
  if (!/[A-Za-z]/.test(pw)) problems.push("one letter");
  if (!/\d/.test(pw)) problems.push("one digit");
  return problems;
}

// signup email OTP (Afif): ei server register er age code chay kina?
export async function signupOtpEnabled(): Promise<boolean> {
  try {
    const res = await fetch(`${API_BASE}/auth/signup/config`, { cache: "no-store" });
    const json = await res.json().catch(() => null);
    return Boolean(json?.data?.email_otp);
  } catch {
    return false;
  }
}

// register er dhap 1: 6 digit code mail kore. ekta sign kora token dey, code er shathe ferot pathate hoy.
// student: email sob shomoy <reg>@student.sust.edu (server reg_no theke banay).
// teacher: je kono email, role "teacher".
export function sendSignupCodeRequest(email: string, regNo: string, role: "student" | "teacher" = "student") {
  return postJson<{ email_token: string; expires_in_minutes: number; dev_otp?: string }>(
    "/auth/signup/send-code",
    { email, reg_no: regNo, role }
  );
}

// Afif: teacher je kono email diye register kore; account developer er opekkhay thake.
export function teacherSignupRequest(input: {
  full_name: string;
  designation: string;
  email: string;
  password: string;
  confirm_password: string;
  otp?: string;
  email_token?: string;
}) {
  return postJson<{ pending: boolean }>("/auth/teacher-signup", input);
}
