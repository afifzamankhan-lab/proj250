"use client";
// SUST CSE Portal - CR approves new students of their batch (Afif Zaman Khan, 2023331020)
// A student who registers cannot sign in until their CR approves them here.

import React, { useCallback, useEffect, useState } from "react";
import { AuthUser } from "@/lib/api";
import { approveStudent, fetchPendingStudents, rejectStudent } from "@/lib/approvals";

export default function StudentApprovals({ onCount }: { onCount?: (n: number) => void }) {
  const [students, setStudents] = useState<AuthUser[]>([]);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState("");
  const [msg, setMsg] = useState("");
  const [error, setError] = useState("");

  const load = useCallback(async () => {
    try {
      const res = await fetchPendingStudents();
      setStudents(res.students);
      onCount?.(res.students.length);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not load requests");
    } finally {
      setLoading(false);
    }
  }, [onCount]);

  useEffect(() => {
    const id = requestAnimationFrame(() => void load());
    return () => cancelAnimationFrame(id);
  }, [load]);

  const decide = async (s: AuthUser, approve: boolean) => {
    const name = s.student?.full_name || s.teacher?.full_name || s.email;
    if (!approve && !window.confirm(`Reject and delete the request from ${name}?`)) return;
    setBusy(s.id);
    setError("");
    setMsg("");
    try {
      await (approve ? approveStudent(s.id) : rejectStudent(s.id));
      setMsg(approve ? `${name} is approved and can sign in now.` : `Request from ${name} was rejected.`);
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Action failed");
    } finally {
      setBusy("");
    }
  };

  return (
    <div style={{ background: "#ffffff", border: "1.5px solid #cbd5e1", borderRadius: 16, padding: 20 }}>
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 10, marginBottom: 6 }}>
        <h3 style={{ fontWeight: 800, fontSize: 17, color: "#0f172a" }}>✅ New Account Requests</h3>
        <button className="btn btn-secondary" onClick={() => { setLoading(true); void load(); }} style={{ fontSize: 13, padding: "6px 12px" }}>
          Refresh
        </button>
      </div>
      <p style={{ fontSize: 13, color: "#64748b", marginBottom: 14 }}>
        New accounts waiting for you. Check the name and registration number (or teacher email), then approve.
      </p>

      {msg && <div style={{ background: "#f0fdf4", border: "1.5px solid #86efac", borderRadius: 10, padding: "8px 12px", fontSize: 13, color: "#166534", fontWeight: 600, marginBottom: 12 }}>✓ {msg}</div>}
      {error && <div style={{ background: "#fef2f2", border: "1.5px solid #fecaca", borderRadius: 10, padding: "8px 12px", fontSize: 13, color: "#b91c1c", fontWeight: 600, marginBottom: 12 }}>{error}</div>}

      {loading ? (
        <p style={{ fontSize: 14, color: "#64748b" }}>Loading…</p>
      ) : students.length === 0 ? (
        <p style={{ fontSize: 14, color: "#64748b", padding: "18px 0", textAlign: "center" }}>No pending requests.</p>
      ) : (
        <div style={{ display: "flex", flexDirection: "column", gap: 10 }}>
          {students.map(s => (
            <div key={s.id} className="approval-row" style={{
              display: "flex", alignItems: "center", justifyContent: "space-between", gap: 12, flexWrap: "wrap",
              border: "1.5px solid #e2e8f0", borderRadius: 12, padding: "12px 14px",
            }}>
              <div style={{ minWidth: 0 }}>
                <div style={{ fontWeight: 800, color: "#0f172a", fontSize: 15, display: "flex", alignItems: "center", gap: 8 }}>
                  {s.student?.full_name || s.teacher?.full_name}
                  <span style={{
                    fontSize: 11, fontWeight: 800, padding: "2px 8px", borderRadius: 999,
                    background: s.role === "teacher" ? "#f5f3ff" : "#eff6ff", color: s.role === "teacher" ? "#6d28d9" : "#1a5fb4",
                  }}>{s.role === "teacher" ? "Teacher" : "Student"}</span>
                </div>
                <div style={{ fontSize: 13, color: "#475569", wordBreak: "break-all" }}>
                  {s.role === "teacher"
                    ? `${s.teacher?.designation || "Teacher"} · ${s.email}`
                    : `${s.student?.reg_no} · Section ${s.student?.section} · ${s.email}`}
                </div>
              </div>
              <div style={{ display: "flex", gap: 8 }}>
                <button className="btn btn-primary" disabled={busy === s.id} onClick={() => void decide(s, true)} style={{ fontSize: 13, padding: "8px 14px" }}>
                  Approve
                </button>
                <button className="btn btn-secondary" disabled={busy === s.id} onClick={() => void decide(s, false)} style={{ fontSize: 13, padding: "8px 14px", color: "#b91c1c" }}>
                  Reject
                </button>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
