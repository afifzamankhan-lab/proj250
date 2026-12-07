"use client";
// SUST CSE Portal - developer: CR management + CR election (Usama, 2023331088)
// portal ta CSE 23 er, tai ekta batch ar ekjon CR. developer protibochor CR bodlay,
// shoja bodle, ba batch er vote khule winner ke boshiye.

import React, { useCallback, useEffect, useState } from "react";
import { AuthUser, fetchStudentsDirectory } from "@/lib/api";
import {
  BatchCR, Election, appointWinner, batchName, closeElection, deleteElection, fetchBatchCRs, fetchElections,
  openElection, setBatchCR,
} from "@/lib/cr";

const BATCHES = ["2023"]; // shudhu CSE 23

const card: React.CSSProperties = { background: "#ffffff", border: "1px solid #d4d4d4", borderRadius: 4, padding: 20 };
const okBox: React.CSSProperties = { background: "#fafafa", border: "1px solid #d4d4d4", borderRadius: 4, padding: "8px 12px", fontSize: 13, color: "#111111", fontWeight: 500, marginBottom: 12 };
const errBox: React.CSSProperties = { background: "#f2f2f2", border: "1px solid #d4d4d4", borderRadius: 4, padding: "8px 12px", fontSize: 13, color: "#111111", fontWeight: 500, marginBottom: 12 };

// ekta batch er approved student (CR ar candidate bachai er jonno), batch prti cache.
function useBatchStudents() {
  const [byBatch, setByBatch] = useState<Record<string, AuthUser[]>>({});
  const load = useCallback((batch: string) => {
    fetchStudentsDirectory(batch).then(list => {
      const approved = list.filter(u => !u.pending && u.student?.reg_no);
      approved.sort((a, b) => (a.student!.reg_no < b.student!.reg_no ? -1 : 1));
      setByBatch(m => ({ ...m, [batch]: approved }));
    });
  }, []);
  return { byBatch, load };
}

const errText = (err: unknown) => (err instanceof Error ? err.message.charAt(0).toUpperCase() + err.message.slice(1) : "Action failed");

// --- protita batch er CR ---

export function CRManagerTab() {
  const [crs, setCrs] = useState<BatchCR[]>([]);
  const [choice, setChoice] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState("");
  const [msg, setMsg] = useState("");
  const [error, setError] = useState("");
  const { byBatch, load } = useBatchStudents();

  const refresh = useCallback(async () => {
    try {
      const list = await fetchBatchCRs();
      setCrs(list);
      setChoice(Object.fromEntries(list.map(c => [c.batch, c.reg_no])));
    } catch (err) {
      setError(errText(err));
    }
  }, []);

  useEffect(() => {
    const id = requestAnimationFrame(() => {
      void refresh();
      BATCHES.forEach(load);
    });
    return () => cancelAnimationFrame(id);
  }, [refresh, load]);

  const save = async (batch: string) => {
    setBusy(batch);
    setMsg("");
    setError("");
    try {
      await setBatchCR(batch, choice[batch] || "");
      setMsg(`CR of ${batchName(batch)} updated. They get the CR Panel on their next page load.`);
      await refresh();
    } catch (err) {
      setError(errText(err));
    } finally {
      setBusy("");
    }
  };

  return (
    <div style={card}>
      <h3 style={{ fontWeight: 600, fontSize: 17, color: "#111111", marginBottom: 4 }}>Batch CRs</h3>
      <p style={{ fontSize: 13, color: "#737373", marginBottom: 14 }}>
        One CR per batch. The CR approves new students of their own batch and books labs. Change it every year here, or run a CR Election.
      </p>
      {msg && <div style={okBox}>{msg}</div>}
      {error && <div style={errBox}>{error}</div>}

      <div style={{ display: "flex", flexDirection: "column", gap: 10 }}>
        {BATCHES.map(batch => {
          const current = crs.find(c => c.batch === batch);
          const students = byBatch[batch] ?? [];
          const changed = (choice[batch] || "") !== (current?.reg_no || "");
          return (
            <div key={batch} style={{
              display: "flex", alignItems: "center", gap: 12, flexWrap: "wrap",
              border: "1px solid #e5e5e5", borderRadius: 4, padding: "12px 14px",
            }}>
              <div style={{ width: 70, fontWeight: 600, color: "#111111" }}>{batchName(batch)}</div>
              <div style={{ flex: "1 1 180px", minWidth: 0 }}>
                <div style={{ fontWeight: 600, color: "#111111", fontSize: 14 }}>
                  {current?.reg_no ? current.name || current.reg_no : <span style={{ color: "#a3a3a3" }}>No CR yet</span>}
                </div>
                {current?.reg_no && <div style={{ fontSize: 12, color: "#737373" }}>{current.reg_no}</div>}
              </div>
              <select
                className="input-field"
                style={{ flex: "1 1 220px", maxWidth: 300 }}
                value={choice[batch] || ""}
                onChange={e => setChoice(c => ({ ...c, [batch]: e.target.value }))}
              >
                <option value="">— choose a student —</option>
                {students.map(s => (
                  <option key={s.id} value={s.student!.reg_no}>{s.student!.reg_no} · {s.student!.full_name}</option>
                ))}
              </select>
              <button className="btn btn-primary" disabled={!changed || !choice[batch] || busy === batch}
                onClick={() => void save(batch)} style={{ fontSize: 13, padding: "8px 14px" }}>
                {busy === batch ? "Saving…" : "Make CR"}
              </button>
            </div>
          );
        })}
      </div>
    </div>
  );
}

// --- CR election ---

export function ElectionsTab() {
  const [elections, setElections] = useState<Election[]>([]);
  const [crs, setCrs] = useState<BatchCR[]>([]);
  const [batch, setBatch] = useState("2023");
  const [title, setTitle] = useState("");
  const [picked, setPicked] = useState<string[]>([]);
  const [busy, setBusy] = useState("");
  const [msg, setMsg] = useState("");
  const [error, setError] = useState("");
  const { byBatch, load } = useBatchStudents();

  const refresh = useCallback(async () => {
    try {
      const [e, c] = await Promise.all([fetchElections(), fetchBatchCRs()]);
      setElections(e);
      setCrs(c);
    } catch (err) {
      setError(errText(err));
    }
  }, []);

  useEffect(() => {
    const id = requestAnimationFrame(() => void refresh());
    return () => cancelAnimationFrame(id);
  }, [refresh]);

  useEffect(() => {
    const id = requestAnimationFrame(() => load(batch));
    return () => cancelAnimationFrame(id);
  }, [batch, load]);

  const run = async (key: string, action: () => Promise<string>) => {
    setBusy(key);
    setMsg("");
    setError("");
    try {
      setMsg(await action());
      await refresh();
    } catch (err) {
      setError(errText(err));
    } finally {
      setBusy("");
    }
  };

  const open = () =>
    run("open", async () => {
      const m = await openElection(batch, title.trim(), picked);
      setPicked([]);
      setTitle("");
      return m;
    });

  const toggle = (reg: string) => setPicked(p => (p.includes(reg) ? p.filter(r => r !== reg) : [...p, reg]));
  const students = byBatch[batch] ?? [];
  const hasOpen = elections.some(e => e.batch === batch && e.status === "open");

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 16 }}>
      {msg && <div style={{ ...okBox, marginBottom: 0 }}>{msg}</div>}
      {error && <div style={{ ...errBox, marginBottom: 0 }}>{error}</div>}

      <div style={card}>
        <h3 style={{ fontWeight: 600, fontSize: 17, color: "#111111", marginBottom: 4 }}>Open a CR Election</h3>
        <p style={{ fontSize: 13, color: "#737373", marginBottom: 14 }}>
          Pick a batch and at least 2 candidates. Only students of that batch can vote, one vote each. Close it when voting is over, then appoint the winner as CR.
        </p>
        <div style={{ display: "flex", gap: 10, flexWrap: "wrap", marginBottom: 12 }}>
          <select className="input-field" style={{ maxWidth: 160 }} value={batch}
            onChange={e => { setBatch(e.target.value); setPicked([]); }}>
            {BATCHES.map(b => <option key={b} value={b}>{batchName(b)}</option>)}
          </select>
          <input className="input-field" style={{ flex: "1 1 240px" }} maxLength={100}
            placeholder={`Title (default: CR Election - ${batchName(batch)})`} value={title} onChange={e => setTitle(e.target.value)} />
        </div>
        <div style={{
          border: "1px solid #e5e5e5", borderRadius: 4, padding: 10, maxHeight: 220, overflowY: "auto",
          display: "grid", gridTemplateColumns: "repeat(auto-fill, minmax(230px, 1fr))", gap: 6,
        }}>
          {students.length === 0 && <span style={{ fontSize: 13, color: "#737373" }}>Loading students…</span>}
          {students.map(s => (
            <label key={s.id} style={{ display: "flex", alignItems: "center", gap: 8, fontSize: 13, color: "#525252", cursor: "pointer", padding: "4px 6px", borderRadius: 4, background: picked.includes(s.student!.reg_no) ? "#f2f2f2" : "transparent" }}>
              <input type="checkbox" checked={picked.includes(s.student!.reg_no)} onChange={() => toggle(s.student!.reg_no)} />
              <span><b>{s.student!.reg_no}</b> · {s.student!.full_name}</span>
            </label>
          ))}
        </div>
        <div style={{ display: "flex", alignItems: "center", gap: 12, marginTop: 12, flexWrap: "wrap" }}>
          <button className="btn btn-primary" disabled={picked.length < 2 || hasOpen || busy === "open"} onClick={() => void open()}>
            {busy === "open" ? "Opening…" : `Open voting (${picked.length} candidates)`}
          </button>
          {hasOpen && <span style={{ fontSize: 13, color: "#111111", fontWeight: 500 }}>{batchName(batch)} already has an open election.</span>}
        </div>
      </div>

      <div style={card}>
        <h3 style={{ fontWeight: 600, fontSize: 17, color: "#111111", marginBottom: 12 }}>Elections</h3>
        {elections.length === 0 && <p style={{ fontSize: 14, color: "#737373" }}>No elections yet.</p>}
        <div style={{ display: "flex", flexDirection: "column", gap: 14 }}>
          {elections.map(e => {
            const winner = e.candidates.find(c => c.reg_no === e.winner_reg);
            const appointed = e.winner_reg !== "" && crs.find(c => c.batch === e.batch)?.reg_no === e.winner_reg;
            return (
              <div key={e.id} style={{ border: "1px solid #e5e5e5", borderRadius: 4, padding: 14 }}>
                <div style={{ display: "flex", justifyContent: "space-between", gap: 10, flexWrap: "wrap", marginBottom: 10 }}>
                  <div>
                    <div style={{ fontWeight: 600, color: "#111111" }}>{e.title}</div>
                    <div style={{ fontSize: 12, color: "#737373" }}>
                      {batchName(e.batch)} · {e.total_votes} vote{e.total_votes === 1 ? "" : "s"} · opened {new Date(e.created_at).toLocaleDateString()}
                    </div>
                  </div>
                  <span style={{
                    alignSelf: "flex-start", fontSize: 12, fontWeight: 600, padding: "3px 10px", borderRadius: 4,
                    background: "#f2f2f2", color: e.status === "open" ? "#111111" : "#525252",
                  }}>{e.status === "open" ? "Voting open" : "Closed"}</span>
                </div>
                {e.candidates.map(c => {
                  const pct = e.total_votes ? Math.round((c.votes * 100) / e.total_votes) : 0;
                  return (
                    <div key={c.reg_no} style={{ marginBottom: 6 }}>
                      <div style={{ display: "flex", justifyContent: "space-between", fontSize: 13, color: "#525252" }}>
                        <span>{""}<b>{c.name}</b> · {c.reg_no}</span>
                        <span style={{ fontWeight: 600 }}>{c.votes} ({pct}%)</span>
                      </div>
                      <div style={{ height: 6, background: "#f2f2f2", borderRadius: 4, overflow: "hidden" }}>
                        <div style={{ width: `${pct}%`, height: "100%", background: "#111111" }} />
                      </div>
                    </div>
                  );
                })}
                <div style={{ display: "flex", gap: 8, marginTop: 10, flexWrap: "wrap", alignItems: "center" }}>
                  {e.status === "open" && (
                    <button className="btn btn-secondary" disabled={busy === e.id} style={{ fontSize: 13, padding: "7px 14px" }}
                      onClick={() => {
                        if (window.confirm(`Close voting for ${e.title}?`)) {
                          void run(e.id, async () => {
                            const res = await closeElection(e.id);
                            return res.winner_reg ? `Voting closed. Winner: ${res.winner_reg}` : "Voting closed. No single winner (tie or no votes).";
                          });
                        }
                      }}>Close voting</button>
                  )}
                  {e.status === "closed" && winner && !appointed && (
                    <button className="btn btn-primary" disabled={busy === e.id} style={{ fontSize: 13, padding: "7px 14px" }}
                      onClick={() => void run(e.id, () => appointWinner(e.id))}>
                      Appoint {winner.name} as CR
                    </button>
                  )}
                  {appointed && <span style={{ fontSize: 13, color: "#111111", fontWeight: 600 }}>{winner?.name} is the CR of {batchName(e.batch)}</span>}
                  {e.status === "closed" && !winner && <span style={{ fontSize: 13, color: "#111111", fontWeight: 500 }}>No single winner (tie or no votes). Open a new election.</span>}
                  {e.status === "closed" && (
                    <button className="btn btn-secondary" disabled={busy === e.id} style={{ fontSize: 13, padding: "7px 14px", marginLeft: "auto" }}
                      onClick={() => {
                        if (window.confirm(`Delete "${e.title}" and its votes? The current CR stays.`)) void run(e.id, () => deleteElection(e.id));
                      }}>Delete</button>
                  )}
                </div>
              </div>
            );
          })}
        </div>
      </div>
    </div>
  );
}
