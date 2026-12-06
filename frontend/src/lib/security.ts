// SUST CSE Portal - Account security API client (Usama - Day 6)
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

// Step 1: ask the Go server to email a 6-digit code. dev_otp only exists in local development.
export function forgotPasswordRequest(login: string) {
  return postJson<{ expires_in_minutes: number; dev_otp?: string }>("/auth/forgot-password", { login });
}

// Step 2: send the code + new password. On success every old session is logged out.
export function resetPasswordRequest(input: {
  login: string;
  otp: string;
  new_password: string;
  confirm_password: string;
}) {
  return postJson<null>("/auth/reset-password", input);
}

// Logged-in password change (existing Go endpoint from Day 1).
export function changePasswordRequest(oldPassword: string, newPassword: string) {
  return postJson<null>("/auth/change-password", { old_password: oldPassword, new_password: newPassword }, true);
}

// Same rule as Go's auth.ValidatePasswordStrength, so the user sees the problem before submitting.
export function passwordProblems(pw: string): string[] {
  const problems: string[] = [];
  if (pw.length < 8) problems.push("at least 8 characters");
  if (pw.length > 72) problems.push("at most 72 characters");
  if (!/[A-Za-z]/.test(pw)) problems.push("one letter");
  if (!/\d/.test(pw)) problems.push("one digit");
  return problems;
}

// Signup email OTP (Afif): does this server ask for a code before registering?
export async function signupOtpEnabled(): Promise<boolean> {
  try {
    const res = await fetch(`${API_BASE}/auth/signup/config`, { cache: "no-store" });
    const json = await res.json().catch(() => null);
    return Boolean(json?.data?.email_otp);
  } catch {
    return false;
  }
}

// Step 1 of registration: email a 6-digit code. Returns a signed token to send back with the code.
// Students: email is always <reg>@student.sust.edu (the server builds it from reg_no).
// Teachers: any email, role "teacher".
export function sendSignupCodeRequest(email: string, regNo: string, role: "student" | "teacher" = "student") {
  return postJson<{ email_token: string; expires_in_minutes: number; dev_otp?: string }>(
    "/auth/signup/send-code",
    { email, reg_no: regNo, role }
  );
}

// Afif: a teacher registers with any email; the account waits for the developer.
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
