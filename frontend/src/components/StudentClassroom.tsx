"use client";
// SUST CSE Portal - Student "My Class" (Afif Zaman Khan - Day 7)
// Shows the attendance that teachers really took (from the Teacher Panel) and
// every assignment / class test / viva the teachers pushed to this batch.
// The Go API only returns THIS student's own marks (reg no from the JWT).

import React, { useEffect, useMemo, useState } from "react";
import {
  KIND_ICON,
  STATUS_STYLE,
  StudentOverview,
  daysLeft,
  fetchMyClass,
  prettyDate,
} from "@/lib/classroom";

const card: React.CSSProperties = {
  background: "#ffffff", border: "1.5px solid #e2e8f0", borderRadius: 14, padding: 18,
  boxShadow: "0 1px 3px rgba(15,23,42,0.05)",
};

export default function StudentClassroom({ batchLabel }: { batchLabel: string }) {
  const [data, setData] = useState<StudentOverview | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    fetchMyClass()
      .then(d => active && setData(d))
      .catch(err => active && setError(err instanceof Error ? err.message : "Could not load your class"));
    return () => {
      active = false;
    };
  }, []);

  // Upcoming items first (nearest deadline on top), then the rest, newest first.
  const posts = useMemo(() => {
    if (!data) return [];
    const upcoming = data.posts.filter(p => p.due_date && daysLeft(p.due_date) >= 0)
      .sort((a, b) => a.due_date.localeCompare(b.due_date));
    const rest = data.posts.filter(p => !upcoming.includes(p));
    return [...upcoming, ...rest];
  }, [data]);

  if (error) return <div style={{ ...card, color: "#b91c1c", fontWeight: 700 }}>{error}</div>;
  if (!data) return <div style={card}>Loading your class…</div>;

  const overall = STATUS_STYLE[data.overall_status] ?? STATUS_STYLE.NO_CLASSES_YET;

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 18 }}>
      <div style={{ ...card, display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 12 }}>
        <div>
          <h2 style={{ margin: 0, fontSize: 20, color: "#0f172a" }}>My Class · {batchLabel}</h2>
          <div style={{ fontSize: 13, color: "#64748b", marginTop: 4 }}>
            Attendance taken by your teachers in the Teacher Panel, and updates they pushed to your batch.
          </div>
        </div>
        <div style={{ textAlign: "right" }}>
          <div style={{ fontSize: 28, fontWeight: 900, color: overall.text }}>{data.overall_percentage}%</div>
          <span style={{ padding: "3px 10px", borderRadius: 99, fontSize: 11, fontWeight: 800,
            background: overall.bg, border: `1px solid ${overall.border}`, color: overall.text }}>{overall.label}</span>
        </div>
      </div>

      <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fill, minmax(300px, 1fr))", gap: 14 }}>
        {data.courses.map(c => {
          const st = STATUS_STYLE[c.status] ?? STATUS_STYLE.NO_CLASSES_YET;
          return (
            <div key={c.offering.id} style={{ ...card, borderLeft: `5px solid ${st.text}` }}>
              <div style={{ fontSize: 12, fontWeight: 800, color: "#64748b" }}>{c.offering.course_code}</div>
              <div style={{ fontWeight: 800, fontSize: 14, color: "#0f172a", minHeight: 38 }}>{c.offering.course_title}</div>
              <div style={{ fontSize: 12, color: "#64748b", marginBottom: 10 }}>👩‍🏫 {c.offering.teacher_name}</div>

              <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
                <div style={{ flex: 1, height: 8, background: "#e2e8f0", borderRadius: 99 }}>
                  <div style={{ width: `${c.percentage}%`, height: 8, borderRadius: 99, background: st.text }} />
                </div>
                <b style={{ fontSize: 14 }}>{c.held ? `${c.percentage}%` : "—"}</b>
              </div>
              <div style={{ fontSize: 12, color: "#475569", marginTop: 6, fontWeight: 600 }}>
                {c.held === 0
                  ? "Your teacher has not taken attendance yet."
                  : `${c.attended} of ${c.held} classes · ${
                      c.needed_to_pass > 0
                        ? `attend the next ${c.needed_to_pass} class${c.needed_to_pass > 1 ? "es" : ""} to reach 75%`
                        : `you can miss ${c.safe_bunks} class${c.safe_bunks === 1 ? "" : "es"} and stay above 75%`
                    }`}
              </div>

              {c.recent.length > 0 && (
                <div style={{ display: "flex", gap: 5, marginTop: 10, flexWrap: "wrap" }}>
                  {c.recent.map(d => (
                    <span key={d.date} title={`${prettyDate(d.date)}: ${d.present ? "Present" : "Absent"}`} style={{
                      fontSize: 11, fontWeight: 800, padding: "3px 7px", borderRadius: 7,
                      background: d.present ? "#f0fdf4" : "#fef2f2", color: d.present ? "#166534" : "#b91c1c",
                      border: `1px solid ${d.present ? "#86efac" : "#fca5a5"}`,
                    }}>
                      {d.date.slice(8)}/{d.date.slice(5, 7)} {d.present ? "P" : "A"}
                    </span>
                  ))}
                </div>
              )}
            </div>
          );
        })}
      </div>

      <div style={card}>
        <h3 style={{ margin: "0 0 10px", fontSize: 16, color: "#0f172a" }}>📣 From your teachers ({posts.length})</h3>
        {posts.length === 0 && <div style={{ color: "#64748b", fontSize: 14 }}>No assignments, class tests or vivas yet.</div>}
        {posts.map(p => {
          const left = p.due_date ? daysLeft(p.due_date) : null;
          return (
            <div key={p.id} style={{ borderTop: "1px solid #e2e8f0", padding: "12px 0", display: "flex", gap: 12 }}>
              <div style={{ fontSize: 22 }}>{KIND_ICON[p.kind] ?? "•"}</div>
              <div style={{ flex: 1 }}>
                <div style={{ display: "flex", justifyContent: "space-between", gap: 8, flexWrap: "wrap" }}>
                  <b style={{ fontSize: 14, color: "#0f172a" }}>{p.title}</b>
                  {left !== null && (
                    <span style={{ fontSize: 12, fontWeight: 800, color: left < 0 ? "#64748b" : left <= 2 ? "#dc2626" : "#1a5fb4" }}>
                      {prettyDate(p.due_date)} · {left < 0 ? "done" : left === 0 ? "today" : `in ${left} day${left > 1 ? "s" : ""}`}
                    </span>
                  )}
                </div>
                <div style={{ fontSize: 12, color: "#64748b", fontWeight: 600 }}>
                  {p.kind} · {p.course_code} · {p.author_name}
                </div>
                <div style={{ fontSize: 13, color: "#334155", whiteSpace: "pre-wrap", marginTop: 4 }}>{p.details}</div>
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}
