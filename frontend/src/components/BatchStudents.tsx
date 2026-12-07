"use client";
// SUST CSE Portal - Students of the batch (Afif Zaman Khan, 2023331020)
// The CR types each classmate's registration number and name, one by one.
// That makes an account with no password: the student sets it with
// "Forgot password" (the code goes to their @student.sust.edu mail).
// Every student added here shows up in the teachers' attendance sheets.
// The developer sees the same page with a batch picker.

import React, { useCallback, useEffect, useState } from "react";
import { BatchStudent, addBatchStudent, fetchBatchStudents, renameBatchStudent } from "@/lib/students";

const BATCHES = ["2021", "2022", "2023", "2024", "2025"];
const REG = /^(2021|2022|2023|2024|2025)331\d{3}$/;

const box: React.CSSProperties = { background: "#ffffff", border: "1px solid #d4d4d4", borderRadius: 4, padding: 20 };
const cell: React.CSSProperties = { padding: "8px 10px", borderTop: "1px solid #e5e5e5", fontSize: 14, color: "#111111" };

export default function BatchStudents({ developer = false }: { developer?: boolean }) {
  const [batch, setBatch] = useState(developer ? "2023" : "");
  const [shownBatch, setShownBatch] = useState("");
  const [list, setList] = useState<BatchStudent[]>([]);
  const [loading, setLoading] = useState(true);
  const [regNo, setRegNo] = useState("");
  const [name, setName] = useState("");
  const [busy, setBusy] = useState(false);
  const [editing, setEditing] = useState("");
  const [editName, setEditName] = useState("");
  const [search, setSearch] = useState("");
  const [msg, setMsg] = useState("");
  const [error, setError] = useState("");

  const load = useCallback(async () => {
    try {
      const res = await fetchBatchStudents(batch);
      setList(res.students ?? []);
      setShownBatch(res.batch);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not load the students");
    } finally {
      setLoading(false);
    }
  }, [batch]);

  useEffect(() => {
    const id = requestAnimationFrame(() => void load());
    return () => cancelAnimationFrame(id);
  }, [load]);

  const add = async (e: React.FormEvent) => {
    e.preventDefault();
    setMsg("");
    setError("");
    const reg = regNo.trim();
    if (!REG.test(reg)) {
      setError("Registration number looks like 2023331020.");
      return;
    }
    if (shownBatch && reg.slice(0, 4) !== shownBatch) {
      setError(`This list is for batch ${shownBatch}.`);
      return;
    }
    setBusy(true);
    try {
      await addBatchStudent(reg, name);
      setMsg(`${reg} added.`);
      setRegNo("");
      setName("");
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not add the student");
    } finally {
      setBusy(false);
    }
  };

  const saveName = async (reg: string) => {
    setMsg("");
    setError("");
    setBusy(true);
    try {
      await renameBatchStudent(reg, editName);
      setMsg(`Name of ${reg} updated.`);
      setEditing("");
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not save the name");
    } finally {
      setBusy(false);
    }
  };

  const q = search.trim().toLowerCase();
  const shown = q ? list.filter(s => s.reg_no.includes(q) || s.name.toLowerCase().includes(q)) : list;
  const activated = list.filter(s => s.activated).length;

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 16 }}>
      <div style={box}>
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 10, flexWrap: "wrap" }}>
          <h3 style={{ fontWeight: 600, fontSize: 17, color: "#111111" }}>
            Students{shownBatch ? ` of CSE ${shownBatch.slice(2)}` : ""}
          </h3>
          {developer && (
            <select value={batch} onChange={e => { setLoading(true); setBatch(e.target.value); }}
              className="input-field" style={{ width: 140, padding: "6px 10px" }}>
              {BATCHES.map(b => <option key={b} value={b}>CSE {b.slice(2)}</option>)}
            </select>
          )}
        </div>
        <p style={{ fontSize: 13, color: "#737373", margin: "6px 0 14px" }}>
          Add each student with their registration number and name. They set their own password with
          &quot;Forgot password&quot; on the sign-in page (the code goes to their student mail).
        </p>

        <form onSubmit={add} style={{ display: "flex", gap: 8, flexWrap: "wrap", alignItems: "flex-end" }}>
          <div>
            <label className="input-label">Registration no.</label>
            <input className="input-field" value={regNo} onChange={e => setRegNo(e.target.value)}
              placeholder={`${shownBatch || "2023"}331001`} inputMode="numeric" maxLength={10} style={{ width: 160 }} />
          </div>
          <div style={{ flex: 1, minWidth: 200 }}>
            <label className="input-label">Full name</label>
            <input className="input-field" value={name} onChange={e => setName(e.target.value)} maxLength={100} />
          </div>
          <button className="btn btn-primary" type="submit" disabled={busy || !regNo.trim() || name.trim().length < 3}
            style={{ padding: "10px 18px" }}>
            Add
          </button>
        </form>

        {msg && <p style={{ fontSize: 13, color: "#111111", marginTop: 10 }}>{msg}</p>}
        {error && <p style={{ fontSize: 13, color: "#111111", marginTop: 10, fontWeight: 600 }}>{error}</p>}
      </div>

      <div style={box}>
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 10, flexWrap: "wrap", marginBottom: 10 }}>
          <span style={{ fontSize: 13, color: "#525252" }}>
            {loading ? "" : `${list.length} students · ${activated} have set a password`}
          </span>
          <input className="input-field" value={search} onChange={e => setSearch(e.target.value)}
            placeholder="Search name or reg no" style={{ width: 220, padding: "6px 10px" }} />
        </div>
        {loading ? (
          <p style={{ fontSize: 14, color: "#737373" }}>Loading…</p>
        ) : shown.length === 0 ? (
          <p style={{ fontSize: 14, color: "#737373" }}>No students yet.</p>
        ) : (
          <div style={{ overflowX: "auto" }}>
            <table style={{ width: "100%", borderCollapse: "collapse" }}>
              <thead>
                <tr style={{ textAlign: "left", fontSize: 13, color: "#737373" }}>
                  <th style={{ padding: "8px 10px", fontWeight: 500 }}>Reg no.</th>
                  <th style={{ padding: "8px 10px", fontWeight: 500 }}>Name</th>
                  <th style={{ padding: "8px 10px", fontWeight: 500 }}>Account</th>
                  <th style={{ padding: "8px 10px" }}></th>
                </tr>
              </thead>
              <tbody>
                {shown.map(s => (
                  <tr key={s.reg_no}>
                    <td style={{ ...cell, color: "#525252", whiteSpace: "nowrap" }}>{s.reg_no}</td>
                    <td style={cell}>
                      {editing === s.reg_no ? (
                        <input className="input-field" value={editName} onChange={e => setEditName(e.target.value)}
                          maxLength={100} style={{ padding: "4px 8px" }} autoFocus />
                      ) : s.name}
                    </td>
                    <td style={{ ...cell, color: "#525252" }}>{s.activated ? "Active" : "Not signed in yet"}</td>
                    <td style={{ ...cell, textAlign: "right", whiteSpace: "nowrap" }}>
                      {editing === s.reg_no ? (
                        <>
                          <button className="btn btn-primary" disabled={busy} onClick={() => void saveName(s.reg_no)}
                            style={{ padding: "4px 10px", fontSize: 12 }}>Save</button>{" "}
                          <button className="btn btn-secondary" onClick={() => setEditing("")}
                            style={{ padding: "4px 10px", fontSize: 12 }}>Cancel</button>
                        </>
                      ) : (
                        <button className="btn btn-secondary" onClick={() => { setEditing(s.reg_no); setEditName(s.name); }}
                          style={{ padding: "4px 10px", fontSize: 12 }}>Edit name</button>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  );
}
