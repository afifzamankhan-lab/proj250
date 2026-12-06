// SUST CSE Portal - Course allocation API (Afif Zaman Khan, 2023331020)
// The developer (admin) gives each course to an approved teacher. Course teachers
// change every year. The Go backend checks the admin role again from the JWT.
import { API_BASE, ApiError, authFetch } from "@/lib/api";

export interface CourseRow {
  id: string;
  course_code: string;
  course_title: string;
  batch: string;
  kind: string;
  teacher_name: string;
  teacher_email: string;
}

export interface Teacher {
  email: string;
  name: string;
}

async function call<T>(path: string, method = "GET", body?: unknown): Promise<{ message: string; data: T }> {
  let res: Response;
  try {
    res = await authFetch(`${API_BASE}${path}`, {
      method,
      headers: body === undefined ? undefined : { "Content-Type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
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

export const batchName = (batch: string) => `CSE ${batch.slice(2)}`;

export const fetchAllocations = async () =>
  (await call<{ courses: CourseRow[]; teachers: Teacher[] }>("/classroom/allocations")).data;
export const allocateCourse = async (offeringId: string, teacherEmail: string) =>
  (await call<null>(`/classroom/allocations/${encodeURIComponent(offeringId)}`, "PUT", { teacher_email: teacherEmail })).message;
