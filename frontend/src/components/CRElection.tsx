"use client";
// SUST CSE Portal - Student: CR Election (Usama, 2023331088)
// When the developer opens a CR election for your batch you vote here, once.
// Vote counts stay hidden until voting is closed, so nobody is pushed by them.

import React, { useCallback, useEffect, useState } from "react";
import { Election, batchName, castVote, fetchMyElection } from "@/lib/cr";

export default function CRElection() {
  const [election, setElection] = useState<Election | null>(null);
  const [myVote, setMyVote] = useState("");
  const [picked, setPicked] = useState("");
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [msg, setMsg] = useState("");
  const [error, setError] = useState("");

  const refresh = useCallback(async () => {
    try {
      const data = await fetchMyElection();
      setElection(data.election);
      setMyVote(data.my_vote);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not load the election");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    const id = requestAnimationFrame(() => void refresh());
    return () => cancelAnimationFrame(id);
  }, [refresh]);

  const vote = async () => {
    if (!election || !picked) return;
    const name = election.candidates.find(c => c.reg_no === picked)?.name ?? picked;
    if (!window.confirm(`Vote for ${name}? You cannot change your vote later.`)) return;
    setBusy(true);
    setError("");
    try {
      setMsg(await castVote(election.id, picked));
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not vote");
    } finally {
      setBusy(false);
    }
  };

  const box: React.CSSProperties = { background: "#ffffff", border: "1.5px solid #cbd5e1", borderRadius: 16, padding: 22, maxWidth: 640 };

  if (loading) return <div style={box}><p style={{ color: "#64748b" }}>Loading…</p></div>;

  if (!election) {
    return (
      <div style={box}>
        <h3 style={{ fontWeight: 800, fontSize: 18, color: "#0f172a", marginBottom: 6 }}>🗳️ CR Election</h3>
        <p style={{ fontSize: 14, color: "#64748b" }}>There is no CR election for your batch right now. When the department opens one, you can vote here.</p>
        {error && <p style={{ fontSize: 13, color: "#b91c1c", marginTop: 8 }}>{error}</p>}
      </div>
    );
  }

  const open = election.status === "open";
  const winner = election.candidates.find(c => c.reg_no === election.winner_reg);

  return (
    <div style={box}>
      <div style={{ display: "flex", justifyContent: "space-between", gap: 10, flexWrap: "wrap", marginBottom: 6 }}>
        <h3 style={{ fontWeight: 800, fontSize: 18, color: "#0f172a" }}>🗳️ {election.title}</h3>
        <span style={{
          alignSelf: "flex-start", fontSize: 12, fontWeight: 800, padding: "3px 10px", borderRadius: 999,
          background: open ? "#dcfce7" : "#f1f5f9", color: open ? "#166534" : "#475569",
        }}>{open ? "Voting open" : "Closed"}</span>
      </div>
      <p style={{ fontSize: 13, color: "#64748b", marginBottom: 16 }}>
        {open
          ? myVote
            ? "Thank you, your vote is counted. Results are shown after voting closes."
            : `Choose one candidate for CR of ${batchName(election.batch)}. One vote per student; it cannot be changed.`
          : winner
            ? `Voting is over. ${winner.name} won with ${winner.votes} of ${election.total_votes} votes.`
            : "Voting is over. There was no single winner."}
      </p>

      {msg && <div style={{ background: "#f0fdf4", border: "1.5px solid #86efac", borderRadius: 10, padding: "8px 12px", fontSize: 13, color: "#166534", fontWeight: 600, marginBottom: 12 }}>✓ {msg}</div>}
      {error && <div style={{ background: "#fef2f2", border: "1.5px solid #fecaca", borderRadius: 10, padding: "8px 12px", fontSize: 13, color: "#b91c1c", fontWeight: 600, marginBottom: 12 }}>{error}</div>}

      <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
        {election.candidates.map(c => {
          const mine = myVote === c.reg_no;
          const selectable = open && !myVote;
          const pct = election.total_votes ? Math.round((c.votes * 100) / election.total_votes) : 0;
          return (
            <label key={c.reg_no} style={{
              display: "block", border: `1.5px solid ${picked === c.reg_no || mine ? "#1a5fb4" : "#e2e8f0"}`,
              background: picked === c.reg_no || mine ? "#eff6ff" : "#ffffff",
              borderRadius: 12, padding: "12px 14px", cursor: selectable ? "pointer" : "default",
            }}>
              <div style={{ display: "flex", alignItems: "center", gap: 10 }}>
                {selectable && (
                  <input type="radio" name="cr-vote" checked={picked === c.reg_no} onChange={() => setPicked(c.reg_no)} />
                )}
                <div style={{ flex: 1 }}>
                  <div style={{ fontWeight: 800, color: "#0f172a" }}>
                    {!open && c.reg_no === election.winner_reg ? "🏆 " : ""}{c.name}
                  </div>
                  <div style={{ fontSize: 12, color: "#64748b" }}>{c.reg_no}{mine ? " · your vote" : ""}</div>
                </div>
                {!open && <b style={{ fontSize: 14, color: "#334155" }}>{c.votes} ({pct}%)</b>}
              </div>
              {!open && (
                <div style={{ height: 6, background: "#f1f5f9", borderRadius: 4, overflow: "hidden", marginTop: 8 }}>
                  <div style={{ width: `${pct}%`, height: "100%", background: c.reg_no === election.winner_reg ? "#16a34a" : "#1a5fb4" }} />
                </div>
              )}
            </label>
          );
        })}
      </div>

      {open && !myVote && (
        <button className="btn btn-primary" disabled={!picked || busy} onClick={() => void vote()} style={{ marginTop: 14, width: "100%" }}>
          {busy ? "Voting…" : "Submit my vote"}
        </button>
      )}
    </div>
  );
}
