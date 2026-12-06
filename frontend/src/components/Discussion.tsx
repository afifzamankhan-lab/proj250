"use client";
// SUST CSE Portal - Class Discussion (Usama - Day 7)
// Each batch has its own channel (students + CR + teachers). The "CR Council"
// channel is only for CRs and teachers. Membership is checked in Go
// (internal/discussion), so typing another channel id in the URL gives 403.

import React, { useCallback, useEffect, useRef, useState } from "react";
import { Channel, ChatMessage, deleteMessage, fetchChannels, fetchMessages, sendMessage } from "@/lib/crpanel";

const card: React.CSSProperties = {
  background: "#ffffff", border: "1.5px solid #e2e8f0", borderRadius: 14, padding: 18,
  boxShadow: "0 1px 3px rgba(15,23,42,0.05)",
};

function timeLabel(iso: string) {
  return new Date(iso).toLocaleString("en-GB", { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" });
}

export default function Discussion({ userName, isTeacher = false }: { userName: string; isTeacher?: boolean }) {
  const [channels, setChannels] = useState<Channel[]>([]);
  const [channel, setChannel] = useState("");
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [text, setText] = useState("");
  const [error, setError] = useState("");
  const [sending, setSending] = useState(false);
  const bottomRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    let active = true;
    fetchChannels()
      .then(r => {
        if (!active) return;
        setChannels(r.channels);
        setChannel(c => c || r.channels[0]?.id || "");
      })
      .catch(err => active && setError(err instanceof Error ? err.message : "Could not load channels"));
    return () => {
      active = false;
    };
  }, []);

  const load = useCallback((isActive: () => boolean = () => true) => {
    if (!channel) return Promise.resolve();
    return fetchMessages(channel)
      .then(list => isActive() && setMessages(list))
      .catch(err => isActive() && setError(err instanceof Error ? err.message : "Could not load messages"));
  }, [channel]);

  // Load now, then refresh every 8 seconds while this tab is open.
  useEffect(() => {
    let active = true;
    void load(() => active);
    const timer = setInterval(() => void load(() => active), 8000);
    return () => {
      active = false;
      clearInterval(timer);
    };
  }, [load]);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ block: "nearest" });
  }, [messages.length]);

  const send = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!text.trim()) return;
    setSending(true);
    setError("");
    try {
      await sendMessage(channel, text);
      setText("");
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not send");
    } finally {
      setSending(false);
    }
  };

  const remove = async (id: string) => {
    try {
      await deleteMessage(id);
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not delete");
    }
  };

  const current = channels.find(c => c.id === channel);

  return (
    <div className="chat-grid" style={{ display: "grid", gridTemplateColumns: "220px 1fr", gap: 16, minHeight: 480 }}>
      <div style={card}>
        <div style={{ fontSize: 12, fontWeight: 800, color: "#475569", marginBottom: 8 }}>CHANNELS</div>
        {channels.map(c => (
          <button key={c.id} onClick={() => setChannel(c.id)} style={{
            display: "block", width: "100%", textAlign: "left", padding: "8px 10px", marginBottom: 4, borderRadius: 9,
            cursor: "pointer", fontWeight: 700, fontSize: 13,
            background: c.id === channel ? "#eff6ff" : "transparent",
            border: `1.5px solid ${c.id === channel ? "#93c5fd" : "transparent"}`,
            color: c.id === channel ? "#1a5fb4" : "#334155",
          }}>
            {c.id === "cr-council" ? "🛡️" : "#"} {c.name}
          </button>
        ))}
      </div>

      <div style={{ ...card, display: "flex", flexDirection: "column" }}>
        <div style={{ borderBottom: "1px solid #e2e8f0", paddingBottom: 10, marginBottom: 10 }}>
          <b style={{ fontSize: 16, color: "#0f172a" }}>{current?.name ?? "Discussion"}</b>
          <div style={{ fontSize: 12, color: "#64748b" }}>{current?.description}</div>
        </div>

        <div style={{ flex: 1, overflowY: "auto", maxHeight: 420, display: "flex", flexDirection: "column", gap: 8 }}>
          {messages.length === 0 && <div style={{ color: "#64748b", fontSize: 14 }}>No messages yet. Start the discussion!</div>}
          {messages.map(m => {
            const mine = m.author_name === userName;
            return (
              <div key={m.id} style={{
                alignSelf: mine ? "flex-end" : "flex-start", maxWidth: "75%", padding: "8px 12px", borderRadius: 12,
                background: mine ? "#eff6ff" : m.author_role === "teacher" ? "#f5f3ff" : "#f8fafc",
                border: `1px solid ${mine ? "#bfdbfe" : m.author_role === "teacher" ? "#ddd6fe" : "#e2e8f0"}`,
              }}>
                <div style={{ fontSize: 12, fontWeight: 800, color: "#334155", display: "flex", gap: 6, alignItems: "center" }}>
                  {m.author_name}
                  {m.author_role === "teacher" && <span style={{ color: "#6d28d9" }}>Teacher</span>}
                  {m.is_cr && <span style={{ color: "#1a5fb4" }}>CR</span>}
                  <span style={{ fontWeight: 600, color: "#94a3b8" }}>{timeLabel(m.created_at)}</span>
                  {(mine || isTeacher) && (
                    <button onClick={() => remove(m.id)} title="Delete" style={{
                      background: "none", border: "none", color: "#b91c1c", cursor: "pointer", fontSize: 12, padding: 0,
                    }}>✕</button>
                  )}
                </div>
                <div style={{ fontSize: 14, color: "#0f172a", whiteSpace: "pre-wrap", wordBreak: "break-word" }}>{m.body}</div>
              </div>
            );
          })}
          <div ref={bottomRef} />
        </div>

        {error && <div style={{ color: "#b91c1c", fontWeight: 700, fontSize: 13, marginTop: 8 }}>{error}</div>}
        {channel && (
          <form onSubmit={send} style={{ display: "flex", gap: 8, marginTop: 10 }}>
            <input className="input-field" maxLength={1000} placeholder="Write a message…" value={text}
              onChange={e => setText(e.target.value)} />
            <button className="btn btn-primary" type="submit" disabled={sending || !text.trim()}>Send</button>
          </form>
        )}
      </div>
    </div>
  );
}
