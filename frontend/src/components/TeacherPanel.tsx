"use client";
// SUST CSE Portal - Teacher Panel (Afif Zaman Khan - Day 7)
// A teacher picks one of THEIR courses, takes attendance for the whole class in
// one click, sees who is below 75%, and pushes assignments / class tests / vivas.
// Every rule (own course only, last 14 days only, real students only) is checked
// again in Go: see backend/internal/classroom/service.go.

import React, { useCallback, useEffect, useMemo, useState } from "react";
import NoticeBoard from "@/components/NoticeBoard";
import { AdminOverviewTab, AdminUsersTab } from "@/components/AdminTabs"; // Day 8
import StudentApprovals from "@/components/StudentApprovals"; // Afif: approve new students
import { CRManagerTab, ElectionsTab } from "@/components/DeveloperCR"; // Afif: CRs + CR election
import CourseAllocation from "@/components/CourseAllocation"; // Afif: course teachers per year
import LabBooking from "@/components/LabBooking"; // Day 7 (Usama)
import Discussion from "@/components/Discussion"; // Day 7 (Usama)
import {
  AttendanceReport,
  KIND_ICON,
  Offering,
  RosterView,
  STATUS_STYLE,
  TeacherHome,
  deleteClassPost,
  fetchReport,
  fetchRoster,
  fetchTeacherHome,
  prettyDate,
  pushClassPost,
  saveAttendance,
  todayISO,
} from "@/lib/classroom";

type TeacherTab = "overview" | "users" | "approvals" | "crs" | "elections" | "courses" | "attendance" | "report" | "push" | "notices" | "labs" | "chat";

interface Props {
  name: string;
  email: string;
  designation: string;
  role?: string; // Day 8: "admin" adds the Overview and Users tabs
  onLogout: () => void;
}

const card: React.CSSProperties = {
  background: "#ffffff", border: "1.5px solid #e2e8f0", borderRadius: 14, padding: 20,
  boxShadow: "0 1px 3px rgba(15,23,42,0.05)",
};
const label: React.CSSProperties = { fontSize: 12, fontWeight: 800, color: "#475569", marginBottom: 6, display: "block" };
const btn = (bg: string, color = "#ffffff"): React.CSSProperties => ({
  background: bg, color, border: "none", borderRadius: 9, padding: "9px 16px",
  fontWeight: 800, fontSize: 13, cursor: "pointer",
});

function daysAgoISO(n: number): string {
  const d = new Date(todayISO() + "T00:00:00");
  d.setDate(d.getDate() - n);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
}

function batchLabel(batch: string) {
  return `CSE ${batch.slice(2)}`;
}

export default function TeacherPanel({ name, email, designation, role = "teacher", onLogout }: Props) {
  const isAdmin = role === "admin";
  const [tab, setTab] = useState<TeacherTab>(isAdmin ? "overview" : "attendance");
  const [home, setHome] = useState<TeacherHome | null>(null);
  const [homeError, setHomeError] = useState("");
  const [offeringId, setOfferingId] = useState("");

  useEffect(() => {
    let active = true;
    fetchTeacherHome()
      .then(h => {
        if (!active) return;
        setHome(h);
        if (h.offerings.length > 0) setOfferingId(id => id || h.offerings[0].id);
      })
      .catch(err => active && setHomeError(err instanceof Error ? err.message : "Could not load your courses"));
    return () => {
      active = false;
    };
  }, []);

  const offering = home?.offerings.find(o => o.id === offeringId) ?? null;

  const navItems: { id: TeacherTab; label: string; icon: string }[] = [
    ...(isAdmin
      ? [
          { id: "overview" as TeacherTab, label: "Overview", icon: "🏛️" },
          { id: "users" as TeacherTab, label: "Users", icon: "👥" },
          { id: "approvals" as TeacherTab, label: "Approvals", icon: "✅" },
          { id: "crs" as TeacherTab, label: "CR Management", icon: "👑" },
          { id: "elections" as TeacherTab, label: "CR Election", icon: "🗳️" },
          { id: "courses" as TeacherTab, label: "Teachers & Courses", icon: "👩‍🏫" },
        ]
      : []),
    { id: "attendance", label: "Take Attendance", icon: "✅" },
    { id: "report", label: "Attendance Report", icon: "📊" },
    { id: "push", label: "Push to Class", icon: "📣" },
    { id: "notices", label: "Notice Board", icon: "📢" },
    { id: "labs", label: "Lab Bookings", icon: "🧪" }, // Day 7 (Usama)
    { id: "chat", label: "CR & Class Chat", icon: "💬" }, // Day 7 (Usama)
  ];

  return (
    <div style={{ minHeight: "100vh", background: "#f8fafc", display: "flex", flexDirection: "column" }}>
      <header className="tp-header" style={{
        position: "sticky", top: 0, zIndex: 50, background: "#ffffff", borderBottom: "1.5px solid #cbd5e1",
        padding: "0 28px", height: 64, display: "flex", alignItems: "center", justifyContent: "space-between",
      }}>
        <div style={{ display: "flex", alignItems: "center", gap: 12 }}>
          <div style={{
            width: 38, height: 38, borderRadius: 10, background: isAdmin ? "#b91c1c" : "#7c3aed", color: "#fff",
            display: "flex", alignItems: "center", justifyContent: "center", fontSize: 18,
          }}>{isAdmin ? "🛡️" : "👩‍🏫"}</div>
          <div>
            <div style={{ fontWeight: 800, fontSize: 16, color: "#0f172a" }}>SUST CSE · {isAdmin ? "Developer Panel" : "Teacher Panel"}</div>
            <div style={{ fontSize: 12, color: "#475569", fontWeight: 600 }}>
              {isAdmin ? "Department Admin" : name} · {isAdmin ? "Administrator" : designation || "Teacher"}
            </div>
          </div>
        </div>
        <div style={{ display: "flex", alignItems: "center", gap: 10 }}>
          <span className="hide-mobile" style={{ fontSize: 12, color: "#64748b", fontWeight: 600 }}>{email}</span>
          <button onClick={onLogout} style={btn("#fef2f2", "#b91c1c")}>Logout</button>
        </div>
      </header>

      <div className="tp-body" style={{ display: "flex", flex: 1 }}>
        <aside className="tp-aside" style={{ width: 230, padding: 18, borderRight: "1.5px solid #e2e8f0", background: "#ffffff" }}>
          {navItems.map(n => (
            <button key={n.id} onClick={() => setTab(n.id)} style={{
              display: "flex", alignItems: "center", gap: 10, width: "100%", textAlign: "left",
              padding: "10px 12px", marginBottom: 6, borderRadius: 10, cursor: "pointer", fontSize: 14, fontWeight: 700,
              background: tab === n.id ? "#f5f3ff" : "transparent",
              color: tab === n.id ? "#6d28d9" : "#334155",
              border: `1.5px solid ${tab === n.id ? "#c4b5fd" : "transparent"}`,
            }}>
              <span>{n.icon}</span>{n.label}
            </button>
          ))}
          {home && (
            <div className="tp-aside-extra" style={{ marginTop: 18, fontSize: 12, color: "#64748b", lineHeight: 1.6 }}>
              <b style={{ color: "#334155" }}>{isAdmin ? "All courses" : "My courses"} ({home.offerings.length})</b>
              {home.offerings.map(o => (
                <div key={o.id}>{o.course_code} · {batchLabel(o.batch)}</div>
              ))}
            </div>
          )}
        </aside>

        <main className="tp-main" style={{ flex: 1, padding: 28, minWidth: 0 }}>
          {homeError && <div style={{ ...card, color: "#b91c1c", fontWeight: 700 }}>{homeError}</div>}

          {(tab === "attendance" || tab === "report" || tab === "push") && home && (
            <div style={{ ...card, marginBottom: 18, display: "flex", gap: 14, alignItems: "flex-end", flexWrap: "wrap" }}>
              <div style={{ flex: 1, minWidth: 260 }}>
                <span style={label}>Course &amp; batch</span>
                <select className="input-field" value={offeringId} onChange={e => setOfferingId(e.target.value)}>
                  {home.offerings.map(o => (
                    <option key={o.id} value={o.id}>
                      {o.course_code} — {o.course_title} ({batchLabel(o.batch)}, {o.kind})
                    </option>
                  ))}
                </select>
              </div>
              {offering && (
                <span style={{
                  padding: "6px 12px", borderRadius: 999, fontSize: 12, fontWeight: 800,
                  background: offering.kind === "lab" ? "#f0fdf4" : "#eff6ff",
                  color: offering.kind === "lab" ? "#166534" : "#1a5fb4",
                }}>
                  {offering.kind === "lab" ? "🧪 Sessional" : "📖 Theory"} · {batchLabel(offering.batch)}
                </span>
              )}
            </div>
          )}

          {home && home.offerings.length === 0 && (
            <div style={card}>You are not assigned to any course yet.</div>
          )}

          {tab === "attendance" && offering && home && (
            <TakeAttendance key={offering.id} offering={offering} editWindow={home.edit_window} />
          )}
          {tab === "report" && offering && <ReportView key={offering.id} offering={offering} />}
          {tab === "push" && offering && home && (
            <PushToClass key={offering.id} offering={offering} kinds={home.post_kinds} />
          )}
          {tab === "notices" && <NoticeBoard regNo="" role={isAdmin ? "admin" : "teacher"} batchLabel="All batches" />}
          {tab === "overview" && isAdmin && <AdminOverviewTab />}
          {tab === "users" && isAdmin && <AdminUsersTab />}
          {tab === "approvals" && isAdmin && <StudentApprovals />}
          {tab === "crs" && isAdmin && <CRManagerTab />}
          {tab === "elections" && isAdmin && <ElectionsTab />}
          {tab === "courses" && isAdmin && <CourseAllocation />}
          {tab === "labs" && <LabBooking userName={name} />}
          {tab === "chat" && <Discussion userName={name} isTeacher />}
        </main>
      </div>
    </div>
  );
}

// ─── Take attendance for the whole class ─────────────────────────────────────

function TakeAttendance({ offering, editWindow }: { offering: Offering; editWindow: number }) {
  const [date, setDate] = useState(todayISO());
  const [roster, setRoster] = useState<RosterView | null>(null);
  const [present, setPresent] = useState<Record<string, boolean>>({});
  const [error, setError] = useState("");
  const [flash, setFlash] = useState("");
  const [saving, setSaving] = useState(false);
  const [search, setSearch] = useState("");

  useEffect(() => {
    let active = true;
    fetchRoster(offering.id, date)
      .then(r => {
        if (!active) return;
        setRoster(r);
        setPresent(Object.fromEntries(r.students.map(s => [s.reg_no, s.present])));
        setError("");
      })
      .catch(err => active && setError(err instanceof Error ? err.message : "Could not load the class list"));
    return () => {
      active = false;
    };
  }, [offering.id, date]);

  const students = useMemo(() => {
    const q = search.trim().toLowerCase();
    const list = roster?.date === date ? roster.students : [];
    return q ? list.filter(s => s.reg_no.includes(q) || s.name.toLowerCase().includes(q)) : list;
  }, [roster, date, search]);

  const total = roster?.students.length ?? 0;
  const presentCount = roster ? roster.students.filter(s => present[s.reg_no]).length : 0;

  const setAll = (value: boolean) => {
    if (!roster) return;
    setPresent(Object.fromEntries(roster.students.map(s => [s.reg_no, value])));
  };

  const save = async () => {
    if (!roster) return;
    setSaving(true);
    setError("");
    try {
      const res = await saveAttendance(offering.id, date, roster.students.filter(s => present[s.reg_no]).map(s => s.reg_no));
      setFlash(`${res.updated ? "Updated" : "Saved"}: ${res.present_count} present, ${res.absent_count} absent on ${prettyDate(res.date)}.`);
      setRoster({ ...roster, already_marked: true });
      setTimeout(() => setFlash(""), 4000);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not save attendance");
    } finally {
      setSaving(false);
    }
  };

  return (
    <div style={card}>
      <div style={{ display: "flex", justifyContent: "space-between", gap: 12, flexWrap: "wrap", marginBottom: 14 }}>
        <div>
          <h2 style={{ margin: 0, fontSize: 19, color: "#0f172a" }}>Take attendance</h2>
          <div style={{ fontSize: 13, color: "#64748b", marginTop: 4 }}>
            Everyone starts as present. Tap a student to mark absent, then save once for the whole class.
          </div>
        </div>
        <div>
          <span style={label}>Class date (today or last {editWindow} days)</span>
          <input className="input-field" type="date" value={date} max={todayISO()} min={daysAgoISO(editWindow)}
            onChange={e => e.target.value && setDate(e.target.value)} />
        </div>
      </div>

      {roster?.already_marked && roster.date === date && (
        <div style={{ background: "#fefce8", border: "1px solid #fde047", color: "#854d0e", padding: "8px 12px",
          borderRadius: 9, fontSize: 13, fontWeight: 700, marginBottom: 12 }}>
          Attendance for {prettyDate(date)} is already saved. Saving again will correct it.
        </div>
      )}

      <div style={{ display: "flex", gap: 8, alignItems: "center", flexWrap: "wrap", marginBottom: 12 }}>
        <button onClick={() => setAll(true)} style={btn("#f0fdf4", "#166534")}>All present</button>
        <button onClick={() => setAll(false)} style={btn("#fef2f2", "#b91c1c")}>All absent</button>
        <input className="input-field" style={{ maxWidth: 240 }} placeholder="Search name or reg no"
          value={search} onChange={e => setSearch(e.target.value)} />
        <span style={{ marginLeft: "auto", fontWeight: 800, fontSize: 14, color: "#0f172a" }}>
          ✅ {presentCount} present · ❌ {total - presentCount} absent · {total} students
        </span>
      </div>

      <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fill, minmax(230px, 1fr))", gap: 8 }}>
        {students.map(s => {
          const on = !!present[s.reg_no];
          return (
            <button key={s.reg_no} onClick={() => setPresent(p => ({ ...p, [s.reg_no]: !on }))} style={{
              textAlign: "left", padding: "10px 12px", borderRadius: 10, cursor: "pointer",
              background: on ? "#f0fdf4" : "#fef2f2", border: `1.5px solid ${on ? "#86efac" : "#fca5a5"}`,
            }}>
              <div style={{ display: "flex", justifyContent: "space-between", fontWeight: 800, fontSize: 13, color: "#0f172a" }}>
                <span>{s.name}</span>
                <span style={{ color: on ? "#16a34a" : "#dc2626" }}>{on ? "P" : "A"}</span>
              </div>
              <div style={{ fontSize: 12, color: "#64748b", fontWeight: 600 }}>{s.reg_no}</div>
            </button>
          );
        })}
      </div>
      {roster && total === 0 && <div style={{ color: "#64748b", fontSize: 14 }}>No students of this batch have registered yet.</div>}

      {error && <div style={{ color: "#b91c1c", fontWeight: 700, marginTop: 12 }}>{error}</div>}
      {flash && <div style={{ color: "#166534", fontWeight: 700, marginTop: 12 }}>{flash}</div>}
      <div style={{ marginTop: 16 }}>
        <button onClick={save} disabled={saving || total === 0} style={{ ...btn("#7c3aed"), opacity: saving ? 0.6 : 1 }}>
          {saving ? "Saving…" : `Save attendance for ${prettyDate(date)}`}
        </button>
      </div>
    </div>
  );
}

// ─── Attendance report (who is below 75%) ────────────────────────────────────

function ReportView({ offering }: { offering: Offering }) {
  const [report, setReport] = useState<AttendanceReport | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    fetchReport(offering.id)
      .then(r => active && setReport(r))
      .catch(err => active && setError(err instanceof Error ? err.message : "Could not load the report"));
    return () => {
      active = false;
    };
  }, [offering.id]);

  if (error) return <div style={{ ...card, color: "#b91c1c", fontWeight: 700 }}>{error}</div>;
  if (!report) return <div style={card}>Loading report…</div>;

  return (
    <div style={card}>
      <h2 style={{ margin: "0 0 12px", fontSize: 19, color: "#0f172a" }}>Attendance report</h2>
      <div style={{ display: "flex", gap: 10, flexWrap: "wrap", marginBottom: 16 }}>
        {[
          { k: "Classes held", v: report.classes_held, c: "#1a5fb4" },
          { k: "Students", v: report.students.length, c: "#0f172a" },
          { k: "Below 75%", v: report.at_risk, c: report.at_risk > 0 ? "#dc2626" : "#16a34a" },
        ].map(x => (
          <div key={x.k} style={{ padding: "10px 16px", borderRadius: 12, background: "#f8fafc", border: "1px solid #e2e8f0" }}>
            <div style={{ fontSize: 22, fontWeight: 900, color: x.c }}>{x.v}</div>
            <div style={{ fontSize: 12, fontWeight: 700, color: "#64748b" }}>{x.k}</div>
          </div>
        ))}
      </div>
      <div style={{ overflowX: "auto" }}>
        <table style={{ width: "100%", borderCollapse: "collapse", fontSize: 13 }}>
          <thead>
            <tr style={{ textAlign: "left", color: "#475569" }}>
              <th style={{ padding: 8 }}>Reg no</th><th style={{ padding: 8 }}>Name</th>
              <th style={{ padding: 8 }}>Attended</th><th style={{ padding: 8, width: "30%" }}>Percentage</th>
              <th style={{ padding: 8 }}>Status</th>
            </tr>
          </thead>
          <tbody>
            {report.students.map(s => {
              const st = STATUS_STYLE[s.status] ?? STATUS_STYLE.NO_CLASSES_YET;
              return (
                <tr key={s.reg_no} style={{ borderTop: "1px solid #e2e8f0" }}>
                  <td style={{ padding: 8, fontWeight: 700 }}>{s.reg_no}</td>
                  <td style={{ padding: 8 }}>{s.name}</td>
                  <td style={{ padding: 8 }}>{s.attended} / {s.held}</td>
                  <td style={{ padding: 8 }}>
                    <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
                      <div style={{ flex: 1, height: 8, background: "#e2e8f0", borderRadius: 99 }}>
                        <div style={{ width: `${s.percentage}%`, height: 8, borderRadius: 99, background: st.text }} />
                      </div>
                      <b>{s.percentage}%</b>
                    </div>
                  </td>
                  <td style={{ padding: 8 }}>
                    <span style={{ padding: "3px 9px", borderRadius: 99, fontSize: 11, fontWeight: 800,
                      background: st.bg, border: `1px solid ${st.border}`, color: st.text }}>{st.label}</span>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
      {report.session_dates.length > 0 && (
        <div style={{ marginTop: 14, fontSize: 12, color: "#64748b" }}>
          Class days: {report.session_dates.map(prettyDate).join(" · ")}
        </div>
      )}
    </div>
  );
}

// ─── Push an assignment / class test / viva to the whole class ───────────────

function PushToClass({ offering, kinds }: { offering: Offering; kinds: string[] }) {
  const [form, setForm] = useState({ kind: kinds[0] ?? "Assignment", title: "", details: "", due_date: "" });
  const [posts, setPosts] = useState<AttendanceReport["posts"]>([]);
  const [error, setError] = useState("");
  const [flash, setFlash] = useState("");
  const [sending, setSending] = useState(false);

  const loadPosts = useCallback((isActive: () => boolean = () => true) => {
    return fetchReport(offering.id)
      .then(r => isActive() && setPosts(r.posts))
      .catch(() => undefined);
  }, [offering.id]);

  useEffect(() => {
    let active = true;
    void loadPosts(() => active);
    return () => {
      active = false;
    };
  }, [loadPosts]);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    if (form.title.trim().length < 5) return setError("Title must be at least 5 characters.");
    if (form.details.trim().length < 10) return setError("Details must be at least 10 characters.");
    setSending(true);
    try {
      await pushClassPost(offering.id, form);
      setForm(f => ({ ...f, title: "", details: "", due_date: "" }));
      setFlash(`Pushed to every student of CSE ${offering.batch.slice(2)}.`);
      setTimeout(() => setFlash(""), 4000);
      await loadPosts();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not push the update");
    } finally {
      setSending(false);
    }
  };

  const remove = async (id: string) => {
    if (!window.confirm("Delete this update for the whole class?")) return;
    try {
      await deleteClassPost(id);
      await loadPosts();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not delete");
    }
  };

  return (
    <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(320px, 1fr))", gap: 18 }}>
      <form onSubmit={submit} style={card}>
        <h2 style={{ margin: "0 0 4px", fontSize: 19, color: "#0f172a" }}>Push to class</h2>
        <div style={{ fontSize: 13, color: "#64748b", marginBottom: 14 }}>
          Every student of {offering.course_code} (CSE {offering.batch.slice(2)}) sees this in their “My Class” page.
        </div>
        <span style={label}>Type</span>
        <select className="input-field" value={form.kind} onChange={e => setForm({ ...form, kind: e.target.value })}>
          {kinds.map(k => <option key={k} value={k}>{KIND_ICON[k] ?? "•"} {k}</option>)}
        </select>
        <span style={{ ...label, marginTop: 12 }}>Title</span>
        <input className="input-field" maxLength={120} placeholder="e.g. CT-3 on Graph Algorithms"
          value={form.title} onChange={e => setForm({ ...form, title: e.target.value })} />
        <span style={{ ...label, marginTop: 12 }}>Details</span>
        <textarea className="input-field" rows={5} maxLength={1500} placeholder="Syllabus, room, what to bring, how to submit…"
          value={form.details} onChange={e => setForm({ ...form, details: e.target.value })} />
        <span style={{ ...label, marginTop: 12 }}>Date / deadline (optional)</span>
        <input className="input-field" type="date" min={todayISO()} value={form.due_date}
          onChange={e => setForm({ ...form, due_date: e.target.value })} />
        {error && <div style={{ color: "#b91c1c", fontWeight: 700, marginTop: 10 }}>{error}</div>}
        {flash && <div style={{ color: "#166534", fontWeight: 700, marginTop: 10 }}>{flash}</div>}
        <button type="submit" disabled={sending} style={{ ...btn("#7c3aed"), marginTop: 14, opacity: sending ? 0.6 : 1 }}>
          {sending ? "Pushing…" : "📣 Push to whole class"}
        </button>
      </form>

      <div style={card}>
        <h3 style={{ margin: "0 0 12px", fontSize: 16, color: "#0f172a" }}>Already pushed ({posts.length})</h3>
        {posts.length === 0 && <div style={{ color: "#64748b", fontSize: 14 }}>Nothing pushed for this course yet.</div>}
        {posts.map(p => (
          <div key={p.id} style={{ borderTop: "1px solid #e2e8f0", padding: "10px 0" }}>
            <div style={{ display: "flex", justifyContent: "space-between", gap: 8 }}>
              <b style={{ fontSize: 14 }}>{KIND_ICON[p.kind] ?? "•"} {p.title}</b>
              <button onClick={() => remove(p.id)} style={{ ...btn("transparent", "#b91c1c"), padding: 0 }}>Delete</button>
            </div>
            <div style={{ fontSize: 12, color: "#64748b", fontWeight: 600 }}>
              {p.kind}{p.due_date ? ` · ${prettyDate(p.due_date)}` : ""}
            </div>
            <div style={{ fontSize: 13, color: "#334155", whiteSpace: "pre-wrap", marginTop: 4 }}>{p.details}</div>
          </div>
        ))}
      </div>
    </div>
  );
}
