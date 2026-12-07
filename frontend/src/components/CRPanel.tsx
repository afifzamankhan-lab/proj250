"use client";
// SUST CSE Portal - CR Panel (Usama - Day 7, Afif)
// Shown only to the CR of the batch (the dashboard checks it with the server).
// Students: add every classmate with reg no and name (Afif).
// Approvals: approve students who signed up themselves (Afif).
// Lab Booking and CR chat (Usama).
// The Go API checks again on every request that the caller is the CR.

import React, { useCallback, useState } from "react";
import LabBooking from "@/components/LabBooking";
import Discussion from "@/components/Discussion";
import StudentApprovals from "@/components/StudentApprovals";
import BatchStudents from "@/components/BatchStudents";

type View = "students" | "approvals" | "labs" | "chat";

export default function CRPanel({ userName }: { userName: string }) {
  const [view, setView] = useState<View>("students");
  const [pendingCount, setPendingCount] = useState(0);
  const onCount = useCallback((n: number) => setPendingCount(n), []);

  const tabBtn = (id: View, text: string) => (
    <button onClick={() => setView(id)} style={{
      padding: "8px 16px", borderRadius: 4, fontWeight: 600, fontSize: 13, cursor: "pointer",
      background: view === id ? "#111111" : "#ffffff", color: view === id ? "#ffffff" : "#525252",
      border: `1px solid ${view === id ? "#111111" : "#d4d4d4"}`,
    }}>{text}</button>
  );

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 16 }}>
      <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
        {tabBtn("students", "Students")}
        {tabBtn("approvals", `Approvals${pendingCount ? ` (${pendingCount})` : ""}`)}
        {tabBtn("labs", "Lab Booking")}
        {tabBtn("chat", "Discussion")}
      </div>
      {view === "students" && <BatchStudents />}
      {view === "approvals" && <StudentApprovals onCount={onCount} />}
      {view === "labs" && <LabBooking userName={userName} />}
      {view === "chat" && <Discussion userName={userName} />}
    </div>
  );
}
