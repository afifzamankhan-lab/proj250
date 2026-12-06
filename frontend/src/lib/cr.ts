// SUST CSE Portal - CR management + CR election API (Usama, 2023331088)
// The developer (admin) account picks the CR of each batch and runs CR elections.
// Students vote in their own batch's election.
// Every permission is checked again by the Go backend from the JWT.
import { API_BASE, ApiError, authFetch } from "@/lib/api";

export interface BatchCR {
  batch: string;
  reg_no: string; // "" when the batch has no CR yet
  name: string;
  assigned_at?: string;
}

export interface Candidate {
  reg_no: string;
  name: string;
  votes: number; // hidden (0) for students while the election is open
}

export interface Election {
  id: string;
  batch: string;
  title: string;
  status: "open" | "closed";
  winner_reg: string;
  created_at: string;
  closed_at?: string;
  candidates: Candidate[];
  total_votes: number;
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

// ── Developer ──
export const fetchBatchCRs = async () => (await call<BatchCR[]>("/cr/batches")).data;
export const setBatchCR = async (batch: string, regNo: string) =>
  (await call<null>(`/cr/batches/${encodeURIComponent(batch)}`, "PUT", { reg_no: regNo })).message;
export const fetchElections = async () => (await call<Election[]>("/cr/elections")).data;
export const openElection = async (batch: string, title: string, candidates: string[]) =>
  (await call<Election>("/cr/elections", "POST", { batch, title, candidates })).message;
export const closeElection = async (id: string) =>
  (await call<Election>(`/cr/elections/${encodeURIComponent(id)}/close`, "POST")).data;
export const appointWinner = async (id: string) =>
  (await call<Election>(`/cr/elections/${encodeURIComponent(id)}/appoint`, "POST")).message;

// ── Student ──
export const fetchMyElection = async () =>
  (await call<{ election: Election | null; my_vote: string }>("/cr/my-election")).data;
export const castVote = async (electionId: string, candidateReg: string) =>
  (await call<null>(`/cr/elections/${encodeURIComponent(electionId)}/vote`, "POST", { candidate_reg: candidateReg })).message;
