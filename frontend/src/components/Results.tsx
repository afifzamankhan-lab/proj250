"use client";
// SUST CSE Portal - Results (Afif Zaman Khan, 2023331020)
// StudentResults: the result PDFs the department published for my batch, and
// my own notes (CGPA and course grades I write down myself, seen only by me).
// PublishResults: the developer pastes the link of a result PDF; the server
// saves it and posts a "Result published" notice to that batch.

import React, { useCallback, useEffect, useState } from "react";
import {
  NoteRow,
  PublishedResult,
  deleteResult,
  fetchMyNotes,
  fetchResults,
  publishResult,
  safePdfLink,
  saveMyNotes,
} from "@/lib/results";

const box: React.CSSProperties = { background: "#ffffff", border: "1px solid #d4d4d4", borderRadius: 4, padding: 20 };
const cell: React.CSSProperties = { padding: "8px 10px", borderTop: "1px solid #e5e5e5", fontSize: 14, color: "#111111" };
const head: React.CSSProperties = { padding: "8px 10px", fontWeight: 500, fontSize: 13, color: "#737373", textAlign: "left" };

function day(iso: string) {
  return new Date(iso).toLocaleDateString("en-GB", { day: "numeric", month: "short", year: "numeric" });
}

function ResultTable({ list, onDelete }: { list: PublishedResult[]; onDelete?: (r: PublishedResult) => void }) {
  if (list.length === 0) return <p style={{ fontSize: 14, color: "#737373" }}>No result has been published yet.</p>;
  return (
    <div style={{ overflowX: "auto" }}>
      <table style={{ width: "100%", borderCollapse: "collapse" }}>
        <thead>
          <tr>
            <th style={head}>Result</th>
            {onDelete && <th style={head}>Batch</th>}
            <th style={head}>Published</th>
            <th style={head}></th>
          </tr>
        </thead>
        <tbody>
          {list.map(r => {
            const link = safePdfLink(r.pdf_url);
            return (
              <tr key={r.id}>
                <td style={cell}>{r.title}</td>
                {onDelete && <td style={{ ...cell, color: "#525252" }}>CSE {r.batch.slice(2)}</td>}
                <td style={{ ...cell, color: "#525252", whiteSpace: "nowrap" }}>{day(r.published_at)}</td>
                <td style={{ ...cell, textAlign: "right", whiteSpace: "nowrap" }}>
                  {link && (
                    <a href={link} target="_blank" rel="noopener noreferrer" className="btn btn-secondary"
                      style={{ padding: "4px 10px", fontSize: 12, textDecoration: "none" }}>Open PDF</a>
                  )}{" "}
                  {onDelete && (
                    <button className="btn btn-secondary" onClick={() => onDelete(r)}
                      style={{ padding: "4px 10px", fontSize: 12 }}>Remove</button>
                  )}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}

export function StudentResults({ semesterHint, onCgpa }: { semesterHint: string; onCgpa?: (cgpa: string) => void }) {
  const [list, setList] = useState<PublishedResult[]>([]);
  const [loading, setLoading] = useState(true);
  const [cgpa, setCgpa] = useState("");
  const [rows, setRows] = useState<NoteRow[]>([]);
  const [saving, setSaving] = useState(false);
  const [msg, setMsg] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    Promise.all([fetchResults(), fetchMyNotes()])
      .then(([results, notes]) => {
        if (!active) return;
        setList(results);
        setCgpa(notes.cgpa);
        setRows(notes.rows);
      })
      .catch(err => active && setError(err instanceof Error ? err.message : "Could not load results"))
      .finally(() => active && setLoading(false));
    return () => {
      active = false;
    };
  }, []);

  const setRow = (i: number, key: keyof NoteRow, value: string) =>
    setRows(rs => rs.map((r, j) => (j === i ? { ...r, [key]: value } : r)));

  const save = async () => {
    setSaving(true);
    setMsg("");
    setError("");
    try {
      const saved = await saveMyNotes({ cgpa, rows });
      setCgpa(saved.cgpa);
      setRows(saved.rows ?? []);
      onCgpa?.(saved.cgpa);
      setMsg("Saved.");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not save");
    } finally {
      setSaving(false);
    }
  };

  if (loading) return <p style={{ fontSize: 14, color: "#737373" }}>Loading…</p>;

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 16, maxWidth: 760 }}>
      <div style={box}>
        <h2 style={{ fontWeight: 500, fontSize: 18, color: "#111111", marginBottom: 4 }}>Published results</h2>
        <p style={{ fontSize: 13, color: "#737373", marginBottom: 12 }}>
          The official result PDFs from the department. A notice also comes when a new one is published.
        </p>
        <ResultTable list={list} />
      </div>

      <div style={box}>
        <h2 style={{ fontWeight: 500, fontSize: 18, color: "#111111", marginBottom: 4 }}>My notes</h2>
        <p style={{ fontSize: 13, color: "#737373", marginBottom: 12 }}>
          Write down your own CGPA and grades if you want to keep them here. Only you can see this; it is not an official record.
        </p>
        <div style={{ marginBottom: 12 }}>
          <label className="input-label">CGPA</label>
          <input className="input-field" value={cgpa} onChange={e => setCgpa(e.target.value)} placeholder="e.g. 3.65"
            inputMode="decimal" maxLength={4} style={{ width: 120 }} />
        </div>
        <table style={{ width: "100%", borderCollapse: "collapse", marginBottom: 10 }}>
          <thead>
            <tr>
              <th style={{ ...head, width: 110 }}>Semester</th>
              <th style={head}>Course</th>
              <th style={{ ...head, width: 90 }}>Grade</th>
              <th style={{ ...head, width: 70 }}></th>
            </tr>
          </thead>
          <tbody>
            {rows.map((r, i) => (
              <tr key={i}>
                <td style={{ padding: "4px 6px 4px 0" }}>
                  <input className="input-field" value={r.semester} onChange={e => setRow(i, "semester", e.target.value)}
                    placeholder={semesterHint} maxLength={20} style={{ padding: "6px 8px" }} />
                </td>
                <td style={{ padding: "4px 6px" }}>
                  <input className="input-field" value={r.course} onChange={e => setRow(i, "course", e.target.value)}
                    placeholder="CSE 0613 3163" maxLength={80} style={{ padding: "6px 8px" }} />
                </td>
                <td style={{ padding: "4px 6px" }}>
                  <input className="input-field" value={r.grade} onChange={e => setRow(i, "grade", e.target.value)}
                    placeholder="A" maxLength={10} style={{ padding: "6px 8px" }} />
                </td>
                <td style={{ padding: "4px 0", textAlign: "right" }}>
                  <button className="btn btn-secondary" onClick={() => setRows(rs => rs.filter((_, j) => j !== i))}
                    style={{ padding: "4px 8px", fontSize: 12 }}>Remove</button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        <div style={{ display: "flex", gap: 8, alignItems: "center" }}>
          <button className="btn btn-secondary" disabled={rows.length >= 80}
            onClick={() => setRows(rs => [...rs, { semester: rs[rs.length - 1]?.semester ?? "", course: "", grade: "" }])}
            style={{ padding: "8px 14px", fontSize: 13 }}>Add row</button>
          <button className="btn btn-primary" disabled={saving} onClick={() => void save()}
            style={{ padding: "8px 14px", fontSize: 13 }}>{saving ? "Saving…" : "Save notes"}</button>
          {msg && <span style={{ fontSize: 13, color: "#525252" }}>{msg}</span>}
          {error && <span style={{ fontSize: 13, color: "#111111", fontWeight: 600 }}>{error}</span>}
        </div>
      </div>
    </div>
  );
}

const BATCHES = ["2021", "2022", "2023", "2024", "2025"];

export function PublishResults() {
  const [list, setList] = useState<PublishedResult[]>([]);
  const [batch, setBatch] = useState("2023");
  const [title, setTitle] = useState("");
  const [url, setUrl] = useState("");
  const [busy, setBusy] = useState(false);
  const [msg, setMsg] = useState("");
  const [error, setError] = useState("");

  const load = useCallback(async () => {
    try {
      setList(await fetchResults());
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not load results");
    }
  }, []);

  useEffect(() => {
    const id = requestAnimationFrame(() => void load());
    return () => cancelAnimationFrame(id);
  }, [load]);

  const publish = async (e: React.FormEvent) => {
    e.preventDefault();
    setMsg("");
    setError("");
    if (!safePdfLink(url.trim())) {
      setError("Paste the full https:// link of the PDF.");
      return;
    }
    setBusy(true);
    try {
      setMsg(await publishResult(batch, title, url.trim()));
      setTitle("");
      setUrl("");
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not publish");
    } finally {
      setBusy(false);
    }
  };

  const remove = async (r: PublishedResult) => {
    if (!window.confirm(`Remove "${r.title}"? The notice stays on the Notice Board until you delete it there.`)) return;
    setMsg("");
    setError("");
    try {
      setMsg(await deleteResult(r.id));
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not remove");
    }
  };

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 16, maxWidth: 820 }}>
      <form onSubmit={publish} style={box}>
        <h3 style={{ fontWeight: 600, fontSize: 17, color: "#111111", marginBottom: 4 }}>Publish a result</h3>
        <p style={{ fontSize: 13, color: "#737373", marginBottom: 14 }}>
          Paste the link of the official result PDF (Google Drive, the SUST site, ...). The batch gets a notice with the link.
        </p>
        <div style={{ display: "grid", gridTemplateColumns: "140px 1fr", gap: 10 }}>
          <div>
            <label className="input-label">Batch</label>
            <select className="input-field" value={batch} onChange={e => setBatch(e.target.value)}>
              {BATCHES.map(b => <option key={b} value={b}>CSE {b.slice(2)}</option>)}
            </select>
          </div>
          <div>
            <label className="input-label">Title</label>
            <input className="input-field" value={title} onChange={e => setTitle(e.target.value)}
              placeholder="2/2 term final result" maxLength={150} />
          </div>
        </div>
        <div style={{ marginTop: 10 }}>
          <label className="input-label">PDF link</label>
          <input className="input-field" value={url} onChange={e => setUrl(e.target.value)}
            placeholder="https://..." maxLength={500} />
        </div>
        <div style={{ display: "flex", gap: 10, alignItems: "center", marginTop: 12 }}>
          <button className="btn btn-primary" type="submit" disabled={busy || title.trim().length < 5 || !url.trim()}
            style={{ padding: "9px 18px" }}>{busy ? "Publishing…" : "Publish"}</button>
          {msg && <span style={{ fontSize: 13, color: "#525252" }}>{msg}</span>}
          {error && <span style={{ fontSize: 13, color: "#111111", fontWeight: 600 }}>{error}</span>}
        </div>
      </form>

      <div style={box}>
        <h3 style={{ fontWeight: 600, fontSize: 17, color: "#111111", marginBottom: 10 }}>Published</h3>
        <ResultTable list={list} onDelete={r => void remove(r)} />
      </div>
    </div>
  );
}
