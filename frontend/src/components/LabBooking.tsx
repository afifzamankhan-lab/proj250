"use client";
// SUST CSE Portal - Lab Room Booking (Usama - Day 7)
// Everyone sees which lab (630 / 303 / 304) is booked when. CRs book for their
// own batch; teachers can book for any batch. If a slot is taken, the Go API
// answers 409 with the booking in the way, and we show who booked it.

import React, { useCallback, useEffect, useState } from "react";
import {
  CLOSE_MIN,
  DaySchedule,
  LabConflictError,
  LabPermissions,
  OPEN_MIN,
  addDays,
  bdToday,
  bookLab,
  cancelLabBooking,
  fetchLabDay,
  fetchLabPermissions,
  halfHourOptions,
  toMin,
} from "@/lib/crpanel";

const card: React.CSSProperties = {
  background: "#ffffff", border: "1.5px solid #e2e8f0", borderRadius: 14, padding: 18,
  boxShadow: "0 1px 3px rgba(15,23,42,0.05)",
};
const label: React.CSSProperties = { fontSize: 12, fontWeight: 800, color: "#475569", margin: "10px 0 5px", display: "block" };

const BATCH_COLORS: Record<string, string> = {
  "2021": "#7c3aed", "2022": "#0891b2", "2023": "#1a5fb4", "2024": "#16a34a", "2025": "#ea580c",
};

export default function LabBooking({ userName }: { userName: string }) {
  const [date, setDate] = useState(bdToday());
  const [day, setDay] = useState<DaySchedule | null>(null);
  const [perms, setPerms] = useState<LabPermissions | null>(null);
  const [error, setError] = useState("");
  const [flash, setFlash] = useState("");
  const [busy, setBusy] = useState(false);
  const [form, setForm] = useState({ lab_id: "lab-630", start: "10:00", end: "12:00", course_code: "", purpose: "", batch: "" });

  const load = useCallback((isActive: () => boolean = () => true) => {
    return fetchLabDay(date)
      .then(d => isActive() && setDay(d))
      .catch(err => isActive() && setError(err instanceof Error ? err.message : "Could not load"));
  }, [date]);

  useEffect(() => {
    let active = true;
    void load(() => active);
    fetchLabPermissions().then(p => {
      if (!active) return;
      setPerms(p);
      setForm(f => ({ ...f, batch: f.batch || p.allowed_batches[0] || "" }));
    });
    return () => {
      active = false;
    };
  }, [load]);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    if (toMin(form.end) <= toMin(form.start)) return setError("End time must be after start time.");
    if (form.purpose.trim().length < 3) return setError("Write a short purpose, e.g. “DSA Sessional lab”.");
    setBusy(true);
    try {
      const b = await bookLab({ ...form, date });
      setFlash(`Booked ${b.lab_id.replace("lab-", "Lab ")} ${b.start}–${b.end} for CSE ${b.batch.slice(2)}.`);
      setTimeout(() => setFlash(""), 5000);
      setForm(f => ({ ...f, purpose: "", course_code: "" }));
      await load();
    } catch (err) {
      if (err instanceof LabConflictError) {
        setError(`⛔ ${err.message}`);
        await load();
      } else {
        setError(err instanceof Error ? err.message : "Could not book");
      }
    } finally {
      setBusy(false);
    }
  };

  const cancel = async (id: string) => {
    if (!window.confirm("Cancel this lab booking?")) return;
    try {
      await cancelLabBooking(id);
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not cancel");
    }
  };

  const span = CLOSE_MIN - OPEN_MIN;
  const hours = Array.from({ length: (CLOSE_MIN - OPEN_MIN) / 60 + 1 }, (_, i) => OPEN_MIN / 60 + i);

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 16 }}>
      <div style={{ ...card, display: "flex", justifyContent: "space-between", alignItems: "flex-end", flexWrap: "wrap", gap: 12 }}>
        <div>
          <h2 style={{ margin: 0, fontSize: 19, color: "#0f172a" }}>🧪 Lab Room Booking</h2>
          <div style={{ fontSize: 13, color: "#64748b", marginTop: 4 }}>
            Lab 630 · Lab 303 · Lab 304 — open 08:00 to 18:00. A slot taken by one CR cannot be booked by another.
          </div>
        </div>
        <div style={{ display: "flex", gap: 6, alignItems: "center" }}>
          <button className="btn" onClick={() => setDate(d => addDays(d, -1))} disabled={date <= bdToday()}>◀</button>
          <input className="input-field" type="date" value={date} min={bdToday()} max={addDays(bdToday(), 30)}
            onChange={e => e.target.value && setDate(e.target.value)} />
          <button className="btn" onClick={() => setDate(d => addDays(d, 1))} disabled={date >= addDays(bdToday(), 30)}>▶</button>
        </div>
      </div>

      {/* Timeline: one row per lab, coloured blocks = bookings */}
      <div style={card}>
        <div style={{ display: "flex", marginLeft: 90, position: "relative", height: 18, fontSize: 11, color: "#64748b", fontWeight: 700 }}>
          {hours.map(h => (
            <span key={h} className={h % 2 ? "lab-hour-odd" : undefined} style={{ position: "absolute", left: `${((h * 60 - OPEN_MIN) / span) * 100}%`, transform: "translateX(-50%)" }}>
              {h}:00
            </span>
          ))}
        </div>
        {(day?.labs ?? []).map(lab => (
          <div key={lab.id} style={{ display: "flex", alignItems: "center", marginTop: 8 }}>
            <div style={{ width: 90, fontWeight: 800, fontSize: 13, color: "#0f172a" }}>{lab.name}</div>
            <div style={{ flex: 1, position: "relative", height: 46, background: "#f1f5f9", borderRadius: 8 }}>
              {day?.bookings.filter(b => b.lab_id === lab.id).map(b => (
                <div key={b.id} title={`${b.start}–${b.end} · ${b.purpose} · ${b.booked_by_name}`} style={{
                  position: "absolute", top: 3, bottom: 3, borderRadius: 7, padding: "3px 6px", overflow: "hidden",
                  left: `${((toMin(b.start) - OPEN_MIN) / span) * 100}%`,
                  width: `${((toMin(b.end) - toMin(b.start)) / span) * 100}%`,
                  background: BATCH_COLORS[b.batch] ?? "#475569", color: "#fff", fontSize: 11, fontWeight: 700, lineHeight: 1.3,
                }}>
                  CSE {b.batch.slice(2)} · {b.start}–{b.end}
                  <div style={{ fontWeight: 600, opacity: 0.9, whiteSpace: "nowrap" }}>{b.course_code || b.purpose}</div>
                </div>
              ))}
            </div>
          </div>
        ))}
        {day && (
          <div style={{ marginTop: 12, fontSize: 12, color: "#475569", lineHeight: 1.7 }}>
            {day.labs.map(l => (
              <div key={l.id}>
                <b>{l.name} free:</b> {day.free[l.id]?.length ? day.free[l.id].map(s => `${s.start}–${s.end}`).join(", ") : "fully booked"}
              </div>
            ))}
          </div>
        )}
      </div>

      <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(320px, 1fr))", gap: 16 }}>
        {perms?.can_book ? (
          <form onSubmit={submit} style={card}>
            <h3 style={{ margin: 0, fontSize: 16, color: "#0f172a" }}>
              Book a lab {perms.is_cr && <span style={{ fontSize: 12, color: "#1a5fb4" }}>· CR of CSE {perms.allowed_batches[0]?.slice(2)}</span>}
            </h3>
            <span style={label}>Lab</span>
            <select className="input-field" value={form.lab_id} onChange={e => setForm({ ...form, lab_id: e.target.value })}>
              {(day?.labs ?? []).map(l => <option key={l.id} value={l.id}>{l.name}</option>)}
            </select>
            <div style={{ display: "flex", gap: 10 }}>
              <div style={{ flex: 1 }}>
                <span style={label}>From</span>
                <select className="input-field" value={form.start} onChange={e => setForm({ ...form, start: e.target.value })}>
                  {halfHourOptions(OPEN_MIN, CLOSE_MIN - 30).map(t => <option key={t}>{t}</option>)}
                </select>
              </div>
              <div style={{ flex: 1 }}>
                <span style={label}>To</span>
                <select className="input-field" value={form.end} onChange={e => setForm({ ...form, end: e.target.value })}>
                  {halfHourOptions(OPEN_MIN + 30, CLOSE_MIN).map(t => <option key={t}>{t}</option>)}
                </select>
              </div>
            </div>
            {!perms.is_cr && (
              <>
                <span style={label}>Batch</span>
                <select className="input-field" value={form.batch} onChange={e => setForm({ ...form, batch: e.target.value })}>
                  {perms.allowed_batches.map(b => <option key={b} value={b}>CSE {b.slice(2)}</option>)}
                </select>
              </>
            )}
            <span style={label}>Course code (optional)</span>
            <input className="input-field" maxLength={30} placeholder="e.g. CSE 2258" value={form.course_code}
              onChange={e => setForm({ ...form, course_code: e.target.value })} />
            <span style={label}>Purpose</span>
            <input className="input-field" maxLength={100} placeholder="e.g. DSA Sessional makeup lab" value={form.purpose}
              onChange={e => setForm({ ...form, purpose: e.target.value })} />
            {error && <div style={{ color: "#b91c1c", fontWeight: 700, marginTop: 10, fontSize: 13 }}>{error}</div>}
            {flash && <div style={{ color: "#166534", fontWeight: 700, marginTop: 10, fontSize: 13 }}>{flash}</div>}
            <button className="btn btn-primary" type="submit" disabled={busy} style={{ marginTop: 14, width: "100%" }}>
              {busy ? "Booking…" : `Book for ${date}`}
            </button>
          </form>
        ) : (
          <div style={{ ...card, fontSize: 14, color: "#475569" }}>
            👀 You can see the lab schedule. Only your batch&apos;s <b>CR</b> or a <b>teacher</b> can book a lab.
            {error && <div style={{ color: "#b91c1c", fontWeight: 700, marginTop: 10 }}>{error}</div>}
          </div>
        )}

        <div style={card}>
          <h3 style={{ margin: "0 0 8px", fontSize: 16, color: "#0f172a" }}>Bookings on {date} ({day?.bookings.length ?? 0})</h3>
          {day?.bookings.length === 0 && <div style={{ color: "#64748b", fontSize: 14 }}>All three labs are free all day.</div>}
          {day?.bookings.map(b => (
            <div key={b.id} style={{ borderTop: "1px solid #e2e8f0", padding: "9px 0", display: "flex", justifyContent: "space-between", gap: 8 }}>
              <div>
                <b style={{ fontSize: 13 }}>{b.lab_id.replace("lab-", "Lab ")} · {b.start}–{b.end}</b>
                <span style={{ marginLeft: 6, fontSize: 11, fontWeight: 800, color: BATCH_COLORS[b.batch] }}>CSE {b.batch.slice(2)}</span>
                <div style={{ fontSize: 12, color: "#64748b" }}>
                  {b.course_code && `${b.course_code} · `}{b.purpose} · by {b.booked_by_name}
                  {b.booked_by_role === "teacher" ? " (Teacher)" : " (CR)"}
                </div>
              </div>
              {perms?.can_book && (b.booked_by_name === userName || !perms.is_cr) && (
                <button onClick={() => cancel(b.id)} style={{ background: "none", border: "none", color: "#b91c1c", fontWeight: 800, cursor: "pointer" }}>
                  Cancel
                </button>
              )}
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
