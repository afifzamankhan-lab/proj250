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
import BatchStudents from "@/components/BatchStudents"; // Afif: students of each batch
import { PublishResults } from "@/components/Results"; // Afif: publish result PDF links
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
  setStudentRemoved,
  todayISO,
} from "@/lib/classroom";

type TeacherTab = "overview" | "users" | "students" | "results" | "approvals" | "crs" | "elections" | "courses" | "attendance" | "classlist" | "report" | "push" | "notices" | "labs" | "chat";

interface Props {
  name: string;
  email: string;
  designation: string;
  role?: string; // Day 8: "admin" adds the Overview and Users tabs
  onLogout: () => void;
}

const card: React.CSSProperties = {
  background: "#ffffff", border: "1px solid #e5e5e5", borderRadius: 4, padding: 20,
  boxShadow: "none",
};
const label: React.CSSProperties = { fontSize: 12, fontWeight: 600, color: "#525252", marginBottom: 6, display: "block" };
const btn = (bg: string, color = "#ffffff"): React.CSSProperties => ({
  background: bg, color, border: "none", borderRadius: 4, padding: "9px 16px",
  fontWeight: 600, fontSize: 13, cursor: "pointer",
});

function readSaved<T>(key: string): T | null {
  try {
    const raw = sessionStorage.getItem(key);
    return raw ? (JSON.parse(raw) as T) : null;
  } catch {
    return null;
  }
}
function save(key: string, value: unknown) {
  try {
    sessionStorage.setItem(key, JSON.stringify(value));
  } catch {
    /* storage blocked */
  }
}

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
  // Afif: remember the open tab and course, so a page refresh stays here.
  const [tab, setTab] = useState<TeacherTab>(() => {
    const saved = readSaved<TeacherTab>("sust-teacher-tab");
    const adminOnly: TeacherTab[] = ["overview", "users", "students", "results", "approvals", "crs", "elections", "courses"];
    return saved && (isAdmin || !adminOnly.includes(saved)) ? saved : isAdmin ? "overview" : "attendance";
  });
  useEffect(() => save("sust-teacher-tab", tab), [tab]);
  const [home, setHome] = useState<TeacherHome | null>(null);
  const [homeError, setHomeError] = useState("");
  const [offeringId, setOfferingId] = useState("");

  useEffect(() => {
    let active = true;
    fetchTeacherHome()
      .then(h => {
        if (!active) return;
        setHome(h);
        const saved = readSaved<string>("sust-teacher-course");
        const first = h.offerings.find(o => o.id === saved)?.id ?? h.offerings[0]?.id ?? "";
        setOfferingId(id => id || first);
      })
      .catch(err => active && setHomeError(err instanceof Error ? err.message : "Could not load your courses"));
    return () => {
      active = false;
    };
  }, []);

  const offering = home?.offerings.find(o => o.id === offeringId) ?? null;
  useEffect(() => {
    if (offeringId) save("sust-teacher-course", offeringId);
  }, [offeringId]);

  const navItems: { id: TeacherTab; label: string }[] = [
    ...(isAdmin
      ? [
          { id: "overview" as TeacherTab, label: "Overview" },
          { id: "users" as TeacherTab, label: "Users" },
          { id: "students" as TeacherTab, label: "Students" },
          { id: "results" as TeacherTab, label: "Results" },
          { id: "approvals" as TeacherTab, label: "Approvals" },
          { id: "crs" as TeacherTab, label: "CR Management" },
          { id: "elections" as TeacherTab, label: "CR Election" },
          { id: "courses" as TeacherTab, label: "Teachers & Courses" },
        ]
      : []),
    { id: "attendance", label: "Take Attendance" },
    { id: "classlist", label: "Class List" }, // Afif: remove students who did not register
    { id: "report", label: "Attendance Report" },
    { id: "push", label: "Push to Class" },
    { id: "notices", label: "Notice Board" },
    { id: "labs", label: "Lab Bookings" }, // Day 7 (Usama)
    { id: "chat", label: "CR & Class Chat" }, // Day 7 (Usama)
  ];

  return (
    <div style={{ minHeight: "100vh", background: "#fafafa", display: "flex", flexDirection: "column" }}>
      <header className="tp-header" style={{
        position: "sticky", top: 0, zIndex: 50, background: "#ffffff", borderBottom: "1px solid #d4d4d4",
        padding: "0 28px", height: 64, display: "flex", alignItems: "center", justifyContent: "space-between",
      }}>
        <div style={{ display: "flex", alignItems: "center", gap: 12 }}>
          <div>
            <div style={{ fontWeight: 600, fontSize: 16, color: "#111111" }}>SUST CSE · {isAdmin ? "Developer Panel" : "Teacher Panel"}</div>
            <div style={{ fontSize: 12, color: "#525252", fontWeight: 500 }}>
              {isAdmin ? "Department Admin" : name} · {isAdmin ? "Administrator" : designation || "Teacher"}
            </div>
          </div>
        </div>
        <div style={{ display: "flex", alignItems: "center", gap: 10 }}>
          <span className="hide-mobile" style={{ fontSize: 12, color: "#737373", fontWeight: 500 }}>{email}</span>
          <button onClick={onLogout} style={btn("#f2f2f2", "#111111")}>Logout</button>
        </div>
      </header>

      <div className="tp-body" style={{ display: "flex", flex: 1 }}>
        <aside className="tp-aside" style={{ width: 230, padding: 18, borderRight: "1px solid #e5e5e5", background: "#ffffff" }}>
          {navItems.map(n => (
            <button key={n.id} onClick={() => setTab(n.id)} style={{
              display: "flex", alignItems: "center", gap: 10, width: "100%", textAlign: "left",
              padding: "10px 12px", marginBottom: 6, borderRadius: 4, cursor: "pointer", fontSize: 14, fontWeight: 600,
              background: tab === n.id ? "#f2f2f2" : "transparent",
              color: tab === n.id ? "#111111" : "#525252",
              border: `1px solid ${tab === n.id ? "#111111" : "transparent"}`,
            }}>
              {n.label}
            </button>
          ))}
          {home && (
            <div className="tp-aside-extra" style={{ marginTop: 18, fontSize: 12, color: "#737373", lineHeight: 1.6 }}>
              <b style={{ color: "#525252" }}>{isAdmin ? "All courses" : "My courses"} ({home.offerings.length})</b>
              {home.offerings.map(o => (
                <div key={o.id}>{o.course_code} · {batchLabel(o.batch)}</div>
              ))}
            </div>
          )}
        </aside>

        <main className="tp-main" style={{ flex: 1, padding: 28, minWidth: 0 }}>
          {homeError && <div style={{ ...card, color: "#111111", fontWeight: 600 }}>{homeError}</div>}

          {(tab === "attendance" || tab === "classlist" || tab === "report" || tab === "push") && home && (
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
                  padding: "6px 12px", borderRadius: 4, fontSize: 12, fontWeight: 600,
                  background: offering.kind === "lab" ? "#fafafa" : "#f2f2f2",
                  color: "#111111",
                }}>
                  {offering.kind === "lab" ? "Sessional" : "Theory"} · {batchLabel(offering.batch)}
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
          {tab === "classlist" && offering && <ClassList key={offering.id} offering={offering} />}
          {tab === "report" && offering && <ReportView key={offering.id} offering={offering} />}
          {tab === "push" && offering && home && (
            <PushToClass key={offering.id} offering={offering} kinds={home.post_kinds} />
          )}
          {tab === "notices" && <NoticeBoard regNo="" role={isAdmin ? "admin" : "teacher"} batchLabel="All batches" />}
          {tab === "overview" && isAdmin && <AdminOverviewTab />}
          {tab === "users" && isAdmin && <AdminUsersTab />}
          {tab === "approvals" && isAdmin && <StudentApprovals />}
          {tab === "students" && isAdmin && <BatchStudents developer />}
          {tab === "results" && isAdmin && <PublishResults />}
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
          <h2 style={{ margin: 0, fontSize: 19, color: "#111111" }}>Take attendance</h2>
          <div style={{ fontSize: 13, color: "#737373", marginTop: 4 }}>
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
        <div style={{ background: "#fafafa", border: "1px solid #e5e5e5", color: "#111111", padding: "8px 12px",
          borderRadius: 4, fontSize: 13, fontWeight: 600, marginBottom: 12 }}>
          Attendance for {prettyDate(date)} is already saved. Saving again will correct it.
        </div>
      )}

      <div style={{ display: "flex", gap: 8, alignItems: "center", flexWrap: "wrap", marginBottom: 12 }}>
        <button onClick={() => setAll(true)} style={btn("#fafafa", "#111111")}>All present</button>
        <button onClick={() => setAll(false)} style={btn("#f2f2f2", "#111111")}>All absent</button>
        <input className="input-field" style={{ maxWidth: 240 }} placeholder="Search name or reg no"
          value={search} onChange={e => setSearch(e.target.value)} />
        <span style={{ marginLeft: "auto", fontWeight: 600, fontSize: 14, color: "#111111" }}>
          {presentCount} present · {total - presentCount} absent · {total} students
        </span>
      </div>

      <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fill, minmax(230px, 1fr))", gap: 8 }}>
        {students.map(s => {
          const on = !!present[s.reg_no];
          return (
            <button key={s.reg_no} onClick={() => setPresent(p => ({ ...p, [s.reg_no]: !on }))} style={{
              textAlign: "left", padding: "10px 12px", borderRadius: 4, cursor: "pointer",
              background: on ? "#ffffff" : "#111111", border: "1px solid #111111",
            }}>
              <div style={{ display: "flex", justifyContent: "space-between", fontWeight: 600, fontSize: 13, color: on ? "#111111" : "#ffffff" }}>
                <span>{s.name}</span>
                <span>{on ? "P" : "A"}</span>
              </div>
              <div style={{ fontSize: 12, color: on ? "#737373" : "#d4d4d4", fontWeight: 500 }}>{s.reg_no}</div>
            </button>
          );
        })}
      </div>
      {roster && total === 0 && <div style={{ color: "#737373", fontSize: 14 }}>No students of this batch have registered yet.</div>}

      {error && <div style={{ color: "#111111", fontWeight: 600, marginTop: 12 }}>{error}</div>}
      {flash && <div style={{ color: "#111111", fontWeight: 600, marginTop: 12 }}>{flash}</div>}
      <div style={{ marginTop: 16 }}>
        <button onClick={save} disabled={saving || total === 0} style={{ ...btn("#111111"), opacity: saving ? 0.6 : 1 }}>
          {saving ? "Saving…" : `Save attendance for ${prettyDate(date)}`}
        </button>
      </div>
    </div>
  );
}

// ─── Class list: remove students who did not register for the course ────────
// The list starts as the whole batch. A student who did not register (or takes
// the course with another teacher) is removed here: they leave the attendance
// sheet and the report, and the course leaves their "My Class" page.

function ClassList({ offering }: { offering: Offering }) {
  const [roster, setRoster] = useState<RosterView | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState("");
  const [search, setSearch] = useState("");

  const load = useCallback(async () => {
    try {
      setRoster(await fetchRoster(offering.id, todayISO()));
      setError("");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not load the class list");
    }
  }, [offering.id]);

  useEffect(() => {
    const t = setTimeout(() => void load(), 0);
    return () => clearTimeout(t);
  }, [load]);

  const change = async (regNo: string, name: string, remove: boolean) => {
    if (remove && !window.confirm(`Remove ${name} (${regNo}) from ${offering.course_code}?`)) return;
    setBusy(regNo);
    try {
      await setStudentRemoved(offering.id, regNo, remove);
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not change the class list");
    } finally {
      setBusy("");
    }
  };

  const q = search.trim().toLowerCase();
  const match = (s: { reg_no: string; name: string }) => !q || s.reg_no.includes(q) || s.name.toLowerCase().includes(q);
  const row: React.CSSProperties = {
    display: "flex", justifyContent: "space-between", alignItems: "center", gap: 10,
    padding: "8px 0", borderTop: "1px solid #e5e5e5", fontSize: 14,
  };

  return (
    <div style={card}>
      <h2 style={{ margin: 0, fontSize: 18, color: "#111111" }}>Class list</h2>
      <div style={{ fontSize: 13, color: "#737373", margin: "4px 0 14px" }}>
        Everyone in {batchLabel(offering.batch)} is listed at first. Remove students who did not register for this course.
      </div>
      {error && <div style={{ color: "#111111", fontWeight: 600, marginBottom: 10 }}>{error}</div>}
      {!roster && !error && <div style={{ color: "#737373", fontSize: 14 }}>Loading…</div>}
      {roster && (
        <>
          <input className="input-field" style={{ maxWidth: 260, marginBottom: 12 }} placeholder="Search name or reg no"
            value={search} onChange={e => setSearch(e.target.value)} />
          <div style={{ fontSize: 13, color: "#525252", marginBottom: 4 }}>In this course ({roster.students.length})</div>
          {roster.students.filter(match).map(s => (
            <div key={s.reg_no} style={row}>
              <span>{s.name} <span style={{ color: "#737373" }}>· {s.reg_no}</span></span>
              <button disabled={busy === s.reg_no} onClick={() => void change(s.reg_no, s.name, true)}
                style={btn("#f2f2f2", "#111111")}>Remove</button>
            </div>
          ))}
          {roster.students.length === 0 && <div style={{ color: "#737373", fontSize: 14 }}>No students in this course.</div>}

          {roster.removed.length > 0 && (
            <>
              <div style={{ fontSize: 13, color: "#525252", margin: "20px 0 4px" }}>Removed ({roster.removed.length})</div>
              {roster.removed.filter(match).map(s => (
                <div key={s.reg_no} style={{ ...row, color: "#737373" }}>
                  <span>{s.name} · {s.reg_no}</span>
                  <button disabled={busy === s.reg_no} onClick={() => void change(s.reg_no, s.name, false)}
                    style={btn("#ffffff", "#111111")}>Add back</button>
                </div>
              ))}
            </>
          )}
        </>
      )}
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

  if (error) return <div style={{ ...card, color: "#111111", fontWeight: 600 }}>{error}</div>;
  if (!report) return <div style={card}>Loading report…</div>;

  return (
    <div style={card}>
      <h2 style={{ margin: "0 0 12px", fontSize: 19, color: "#111111" }}>Attendance report</h2>
      <div style={{ display: "flex", gap: 10, flexWrap: "wrap", marginBottom: 16 }}>
        {[
          { k: "Classes held", v: report.classes_held, c: "#111111" },
          { k: "Students", v: report.students.length, c: "#111111" },
          { k: "Below 75%", v: report.at_risk, c: report.at_risk > 0 ? "#111111" : "#111111" },
        ].map(x => (
          <div key={x.k} style={{ padding: "10px 16px", borderRadius: 4, background: "#fafafa", border: "1px solid #e5e5e5" }}>
            <div style={{ fontSize: 22, fontWeight: 600, color: x.c }}>{x.v}</div>
            <div style={{ fontSize: 12, fontWeight: 600, color: "#737373" }}>{x.k}</div>
          </div>
        ))}
      </div>
      <div style={{ overflowX: "auto" }}>
        <table style={{ width: "100%", borderCollapse: "collapse", fontSize: 13 }}>
          <thead>
            <tr style={{ textAlign: "left", color: "#525252" }}>
              <th style={{ padding: 8 }}>Reg no</th><th style={{ padding: 8 }}>Name</th>
              <th style={{ padding: 8 }}>Attended</th><th style={{ padding: 8, width: "30%" }}>Percentage</th>
              <th style={{ padding: 8 }}>Status</th>
            </tr>
          </thead>
          <tbody>
            {report.students.map(s => {
              const st = STATUS_STYLE[s.status] ?? STATUS_STYLE.NO_CLASSES_YET;
              return (
                <tr key={s.reg_no} style={{ borderTop: "1px solid #e5e5e5" }}>
                  <td style={{ padding: 8, fontWeight: 600 }}>{s.reg_no}</td>
                  <td style={{ padding: 8 }}>{s.name}</td>
                  <td style={{ padding: 8 }}>{s.attended} / {s.held}</td>
                  <td style={{ padding: 8 }}>
                    <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
                      <div style={{ flex: 1, height: 8, background: "#e5e5e5", borderRadius: 4 }}>
                        <div style={{ width: `${s.percentage}%`, height: 8, borderRadius: 4, background: st.text }} />
                      </div>
                      <b>{s.percentage}%</b>
                    </div>
                  </td>
                  <td style={{ padding: 8 }}>
                    <span style={{ padding: "3px 9px", borderRadius: 4, fontSize: 11, fontWeight: 600,
                      background: st.bg, border: `1px solid ${st.border}`, color: st.text }}>{st.label}</span>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
      {report.session_dates.length > 0 && (
        <div style={{ marginTop: 14, fontSize: 12, color: "#737373" }}>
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
        <h2 style={{ margin: "0 0 4px", fontSize: 19, color: "#111111" }}>Push to class</h2>
        <div style={{ fontSize: 13, color: "#737373", marginBottom: 14 }}>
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
        {error && <div style={{ color: "#111111", fontWeight: 600, marginTop: 10 }}>{error}</div>}
        {flash && <div style={{ color: "#111111", fontWeight: 600, marginTop: 10 }}>{flash}</div>}
        <button type="submit" disabled={sending} style={{ ...btn("#111111"), marginTop: 14, opacity: sending ? 0.6 : 1 }}>
          {sending ? "Pushing…" : "Push to whole class"}
        </button>
      </form>

      <div style={card}>
        <h3 style={{ margin: "0 0 12px", fontSize: 16, color: "#111111" }}>Already pushed ({posts.length})</h3>
        {posts.length === 0 && <div style={{ color: "#737373", fontSize: 14 }}>Nothing pushed for this course yet.</div>}
        {posts.map(p => (
          <div key={p.id} style={{ borderTop: "1px solid #e5e5e5", padding: "10px 0" }}>
            <div style={{ display: "flex", justifyContent: "space-between", gap: 8 }}>
              <b style={{ fontSize: 14 }}>{KIND_ICON[p.kind] ?? "•"} {p.title}</b>
              <button onClick={() => remove(p.id)} style={{ ...btn("transparent", "#111111"), padding: 0 }}>Delete</button>
            </div>
            <div style={{ fontSize: 12, color: "#737373", fontWeight: 500 }}>
              {p.kind}{p.due_date ? ` · ${prettyDate(p.due_date)}` : ""}
            </div>
            <div style={{ fontSize: 13, color: "#525252", whiteSpace: "pre-wrap", marginTop: 4 }}>{p.details}</div>
          </div>
        ))}
      </div>
    </div>
  );
}
