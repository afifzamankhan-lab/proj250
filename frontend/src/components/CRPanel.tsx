"use client";
// SUST CSE Portal - CR Panel (Usama - Day 7)
// Lab room booking + class discussion in one place. A CR can book labs for
// their batch and talk in the CR Council; other students can view the lab
// schedule and chat in their batch channel.
// Afif: a CR also approves new students of their batch here ("Approvals" tab).

import React, { useCallback, useEffect, useState } from "react";
import LabBooking from "@/components/LabBooking";
import Discussion from "@/components/Discussion";
import StudentApprovals from "@/components/StudentApprovals";
import { fetchPendingStudents } from "@/lib/approvals";

type View = "labs" | "chat" | "approvals";

export default function CRPanel({ userName }: { userName: string }) {
  const [view, setView] = useState<View>("labs");
  const [canApprove, setCanApprove] = useState(false);
  const [pendingCount, setPendingCount] = useState(0);

  // The server decides who is a CR (from the JWT); the tab only shows for them.
  useEffect(() => {
    let active = true;
    fetchPendingStudents()
      .then(res => {
        if (!active) return;
        setCanApprove(res.can_approve);
        setPendingCount(res.students.length);
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, []);

  const onCount = useCallback((n: number) => setPendingCount(n), []);

  const tabBtn = (id: View, text: string) => (
    <button onClick={() => setView(id)} style={{
      padding: "8px 16px", borderRadius: 10, fontWeight: 800, fontSize: 13, cursor: "pointer",
      background: view === id ? "#1a5fb4" : "#ffffff", color: view === id ? "#ffffff" : "#334155",
      border: `1.5px solid ${view === id ? "#1a5fb4" : "#cbd5e1"}`,
    }}>{text}</button>
  );

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 16 }}>
      <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
        {tabBtn("labs", "🧪 Lab Booking")}
        {tabBtn("chat", "💬 Class Discussion")}
        {canApprove && tabBtn("approvals", `✅ Approvals${pendingCount ? ` (${pendingCount})` : ""}`)}
      </div>
      {view === "labs" && <LabBooking userName={userName} />}
      {view === "chat" && <Discussion userName={userName} />}
      {view === "approvals" && canApprove && <StudentApprovals onCount={onCount} />}
    </div>
  );
}
