"use client";
// SUST CSE Portal - CR Panel (Usama - Day 7)
// Lab room booking + class discussion in one place. A CR can book labs for
// their batch and talk in the CR Council; other students can view the lab
// schedule and chat in their batch channel.
// Afif: a CR also approves new students of their batch here ("Approvals" tab)
// and adds every classmate with reg no and name ("Students" tab).

import React, { useCallback, useEffect, useState } from "react";
import LabBooking from "@/components/LabBooking";
import Discussion from "@/components/Discussion";
import StudentApprovals from "@/components/StudentApprovals";
import BatchStudents from "@/components/BatchStudents";
import { fetchPendingStudents } from "@/lib/approvals";

type View = "labs" | "chat" | "approvals" | "students";

export default function CRPanel({ userName }: { userName: string }) {
  const [view, setView] = useState<View>("labs");
  const [canApprove, setCanApprove] = useState(false);
  const [pendingCount, setPendingCount] = useState(0);

  // The server decides who is a CR (from the JWT); the tab only shows for them.
  // Tried up to 3 times: the first request after a server cold start can fail,
  // and then the CR would never see the tab.
  useEffect(() => {
    let active = true;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const load = (attempt: number) => {
      fetchPendingStudents()
        .then(res => {
          if (!active) return;
          setCanApprove(res.can_approve);
          setPendingCount(res.students.length);
        })
        .catch(() => {
          if (active && attempt < 3) timer = setTimeout(() => load(attempt + 1), 1500);
        });
    };
    load(1);
    return () => {
      active = false;
      if (timer) clearTimeout(timer);
    };
  }, []);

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
        {tabBtn("labs", "Lab Booking")}
        {tabBtn("chat", "Class Discussion")}
        {canApprove && tabBtn("students", "Students")}
        {canApprove && tabBtn("approvals", `Approvals${pendingCount ? ` (${pendingCount})` : ""}`)}
      </div>
      {view === "labs" && <LabBooking userName={userName} />}
      {view === "chat" && <Discussion userName={userName} />}
      {view === "approvals" && canApprove && <StudentApprovals onCount={onCount} />}
      {view === "students" && canApprove && <BatchStudents />}
    </div>
  );
}
