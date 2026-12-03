"use client";
// SUST CSE Portal - CR Panel (Usama - Day 7)
// Lab room booking + class discussion in one place. A CR can book labs for
// their batch and talk in the CR Council; other students can view the lab
// schedule and chat in their batch channel.

import React, { useState } from "react";
import LabBooking from "@/components/LabBooking";
import Discussion from "@/components/Discussion";

export default function CRPanel({ userName }: { userName: string }) {
  const [view, setView] = useState<"labs" | "chat">("labs");
  const tabBtn = (id: "labs" | "chat", text: string) => (
    <button onClick={() => setView(id)} style={{
      padding: "8px 16px", borderRadius: 10, fontWeight: 800, fontSize: 13, cursor: "pointer",
      background: view === id ? "#1a5fb4" : "#ffffff", color: view === id ? "#ffffff" : "#334155",
      border: `1.5px solid ${view === id ? "#1a5fb4" : "#cbd5e1"}`,
    }}>{text}</button>
  );

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 16 }}>
      <div style={{ display: "flex", gap: 8 }}>
        {tabBtn("labs", "🧪 Lab Booking")}
        {tabBtn("chat", "💬 Class Discussion")}
      </div>
      {view === "labs" ? <LabBooking userName={userName} /> : <Discussion userName={userName} />}
    </div>
  );
}
