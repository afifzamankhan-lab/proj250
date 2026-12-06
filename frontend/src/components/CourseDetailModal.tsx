"use client";
// SUST CSE Portal - Course syllabus & lab assignment popup (Afif Zaman Khan - Day 3)
// Opens from "View Syllabus & Lab Assignments" on a 4th-semester course card.
// Data: GET /api/v1/courses/details/{code}. Submitting needs a student JWT
// (POST /api/v1/courses/assignments/submit, checked in Go).

import React from "react";
import type { CourseDetailResponse } from "@/lib/api";

interface Props {
  code: string;
  data: CourseDetailResponse | null;
  loading: boolean;
  submittingId: string | null;
  submittedId: string | null;
  onSubmit: (assignmentId: string) => void;
  onClose: () => void;
}

const box: React.CSSProperties = {
  background: "#f8fafc", border: "1.5px solid #e2e8f0", borderRadius: 12, padding: 14, marginBottom: 10,
};

export default function CourseDetailModal({ code, data, loading, submittingId, submittedId, onSubmit, onClose }: Props) {
  return (
    <div
      onClick={onClose}
      style={{
        position: "fixed", inset: 0, zIndex: 200, background: "rgba(15,23,42,0.55)",
        display: "flex", alignItems: "center", justifyContent: "center", padding: 16,
      }}
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-label={`Course details for ${code}`}
        onClick={e => e.stopPropagation()}
        style={{
          background: "#ffffff", borderRadius: 16, width: "100%", maxWidth: 760, maxHeight: "88vh",
          overflowY: "auto", padding: 24, boxShadow: "0 20px 50px rgba(15,23,42,0.35)",
        }}
      >
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", gap: 12, marginBottom: 14 }}>
          <div>
            <div style={{ fontSize: 12, fontWeight: 800, color: "#1a5fb4" }}>{code}</div>
            <div style={{ fontSize: 20, fontWeight: 900, color: "#0f172a" }}>{data?.course.name ?? "Course details"}</div>
          </div>
          <button onClick={onClose} aria-label="Close" style={{
            background: "#f1f5f9", border: "1px solid #cbd5e1", borderRadius: 8, padding: "6px 12px",
            fontWeight: 800, cursor: "pointer", color: "#334155",
          }}>✕</button>
        </div>

        {loading && <div style={box}>Loading syllabus…</div>}
        {!loading && !data && <div style={{ ...box, color: "#b91c1c", fontWeight: 700 }}>Could not load this course. Please try again.</div>}

        {!loading && data && (
          <>
            <div style={{ display: "flex", flexWrap: "wrap", gap: 10, marginBottom: 16 }}>
              {[
                ["👨‍🏫 Teacher", data.course.teacher],
                ["📧 Email", data.teacherEmail],
                ["🏢 Office", data.officeRoom],
                ["🎓 Credits", String(data.course.credits)],
                ["📝 Marks", `Attendance ${data.course.evaluation.attendance} · CT ${data.course.evaluation.classTests} · Final ${data.course.evaluation.semesterFinal}`],
              ].map(([k, v]) => (
                <div key={k} style={{ ...box, marginBottom: 0, flex: "1 1 200px" }}>
                  <div style={{ fontSize: 11, fontWeight: 800, color: "#64748b" }}>{k}</div>
                  <div style={{ fontSize: 13, fontWeight: 700, color: "#0f172a" }}>{v}</div>
                </div>
              ))}
            </div>

            <div style={{ fontWeight: 900, color: "#0f172a", margin: "4px 0 8px" }}>📚 Weekly syllabus</div>
            {data.syllabus.map(t => (
              <div key={t.week} style={{ ...box, display: "flex", gap: 12 }}>
                <div style={{
                  minWidth: 54, height: 30, borderRadius: 8, background: "#eff6ff", color: "#1a5fb4",
                  fontWeight: 900, fontSize: 12, display: "flex", alignItems: "center", justifyContent: "center",
                }}>Week {t.week}</div>
                <div>
                  <div style={{ fontWeight: 800, color: "#0f172a", fontSize: 14 }}>{t.title}</div>
                  <div style={{ fontSize: 13, color: "#475569" }}>{t.description}</div>
                  <div style={{ fontSize: 12, color: "#64748b", marginTop: 2 }}>📖 {t.reference}</div>
                </div>
              </div>
            ))}

            <div style={{ fontWeight: 900, color: "#0f172a", margin: "16px 0 8px" }}>🧪 Lab assignments</div>
            {data.assignments.length === 0 && <div style={box}>No lab assignments for this course.</div>}
            {data.assignments.map(a => {
              const done = a.submitted || submittedId === a.id;
              return (
                <div key={a.id} style={{ ...box, display: "flex", justifyContent: "space-between", gap: 12, flexWrap: "wrap" }}>
                  <div style={{ flex: "1 1 300px" }}>
                    <div style={{ fontWeight: 800, color: "#0f172a", fontSize: 14 }}>{a.title}</div>
                    <div style={{ fontSize: 13, color: "#475569" }}>{a.description}</div>
                    <div style={{ fontSize: 12, color: "#64748b", marginTop: 2 }}>
                      Due {a.dueDate} · {a.maxMarks} marks · {a.labRoom}
                    </div>
                  </div>
                  <button
                    disabled={done || submittingId === a.id}
                    onClick={() => onSubmit(a.id)}
                    style={{
                      alignSelf: "center", border: "none", borderRadius: 9, padding: "9px 16px", fontWeight: 800, fontSize: 13,
                      cursor: done ? "default" : "pointer",
                      background: done ? "#dcfce7" : "#1a5fb4", color: done ? "#166534" : "#ffffff",
                    }}
                  >
                    {done ? "✅ Submitted" : submittingId === a.id ? "Submitting…" : "Submit"}
                  </button>
                </div>
              );
            })}
          </>
        )}
      </div>
    </div>
  );
}
