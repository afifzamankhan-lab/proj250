"use client";
// SUST CSE Portal - Developer: course allocation (Afif Zaman Khan, 2023331020)
// Course teachers change every year. The developer gives each course to an
// approved teacher; that teacher then sees it in their Teacher Panel.

import React, { useCallback, useEffect, useState } from "react";
import { CourseRow, Teacher, allocateCourse, batchName, fetchAllocations } from "@/lib/allocation";

export default function CourseAllocation() {
  const [courses, setCourses] = useState<CourseRow[]>([]);
  const [teachers, setTeachers] = useState<Teacher[]>([]);
  const [choice, setChoice] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState("");
  const [msg, setMsg] = useState("");
  const [error, setError] = useState("");

  const refresh = useCallback(async () => {
    try {
      const data = await fetchAllocations();
      setCourses(data.courses);
      setTeachers(data.teachers);
      setChoice(Object.fromEntries(data.courses.map(c => [c.id, c.teacher_email])));
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not load courses");
    }
  }, []);

  useEffect(() => {
    const id = requestAnimationFrame(() => void refresh());
    return () => cancelAnimationFrame(id);
  }, [refresh]);

  const save = async (c: CourseRow) => {
    setBusy(c.id);
    setMsg("");
    setError("");
    try {
      await allocateCourse(c.id, choice[c.id]);
      const t = teachers.find(x => x.email === choice[c.id]);
      setMsg(`${c.course_code} (${batchName(c.batch)}) now goes to ${t?.name ?? choice[c.id]}.`);
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not save");
    } finally {
      setBusy("");
    }
  };

  return (
    <div style={{ background: "#ffffff", border: "1.5px solid #cbd5e1", borderRadius: 16, padding: 20 }}>
      <h3 style={{ fontWeight: 800, fontSize: 17, color: "#0f172a", marginBottom: 4 }}>👩‍🏫 Course Allocation</h3>
      <p style={{ fontSize: 13, color: "#64748b", marginBottom: 14 }}>
        Give each course to a teacher. Only approved teachers are listed: a new teacher registers, you approve them in Approvals, then pick them here.
      </p>
      {msg && <div style={{ background: "#f0fdf4", border: "1.5px solid #86efac", borderRadius: 10, padding: "8px 12px", fontSize: 13, color: "#166534", fontWeight: 600, marginBottom: 12 }}>✓ {msg}</div>}
      {error && <div style={{ background: "#fef2f2", border: "1.5px solid #fecaca", borderRadius: 10, padding: "8px 12px", fontSize: 13, color: "#b91c1c", fontWeight: 600, marginBottom: 12 }}>{error}</div>}

      <div style={{ display: "flex", flexDirection: "column", gap: 10 }}>
        {courses.map(c => {
          const changed = choice[c.id] !== c.teacher_email;
          return (
            <div key={c.id} style={{
              display: "flex", alignItems: "center", gap: 12, flexWrap: "wrap",
              border: "1.5px solid #e2e8f0", borderRadius: 12, padding: "12px 14px",
            }}>
              <div style={{ flex: "1 1 240px", minWidth: 0 }}>
                <div style={{ fontWeight: 800, color: "#0f172a", fontSize: 14 }}>{c.course_code} — {c.course_title}</div>
                <div style={{ fontSize: 12, color: "#64748b" }}>{batchName(c.batch)} · {c.kind} · now: {c.teacher_name || "—"}</div>
              </div>
              <select className="input-field" style={{ flex: "1 1 220px", maxWidth: 300 }}
                value={choice[c.id] || ""} onChange={e => setChoice(m => ({ ...m, [c.id]: e.target.value }))}>
                {!teachers.some(t => t.email === c.teacher_email) && <option value={c.teacher_email}>{c.teacher_name}</option>}
                {teachers.map(t => <option key={t.email} value={t.email}>{t.name} · {t.email}</option>)}
              </select>
              <button className="btn btn-primary" disabled={!changed || busy === c.id} onClick={() => void save(c)}
                style={{ fontSize: 13, padding: "8px 14px" }}>
                {busy === c.id ? "Saving…" : "Save"}
              </button>
            </div>
          );
        })}
      </div>
    </div>
  );
}
