"use client";
// SUST CSE Portal - Notice Board (Afif Zaman Khan - Day 6)
// Students see their own batch's notices + notices for everyone. CRs/teachers can post.

import React, { useCallback, useEffect, useMemo, useState } from "react";
import {
  Notice,
  NoticePermissions,
  NOTICE_CATEGORIES,
  createNotice,
  deleteNotice,
  fetchNoticePermissions,
  fetchNotices,
} from "@/lib/notices";

interface Props {
  regNo: string;
  role: string;
  batchLabel: string;
}

const CATEGORY_COLORS: Record<string, { bg: string; border: string; text: string }> = {
  Academic: { bg: "#eff6ff", border: "#bfdbfe", text: "#1a5fb4" },
  Exam: { bg: "#fdf4ff", border: "#f0abfc", text: "#86198f" },
  Class: { bg: "#f0fdf4", border: "#86efac", text: "#166534" },
  Event: { bg: "#fff7ed", border: "#fdba74", text: "#9a3412" },
  General: { bg: "#f8fafc", border: "#cbd5e1", text: "#334155" },
};

function timeAgo(iso: string): string {
  const diffMin = Math.max(0, Math.round((Date.now() - new Date(iso).getTime()) / 60000));
  if (diffMin < 1) return "just now";
  if (diffMin < 60) return `${diffMin} min ago`;
  const h = Math.round(diffMin / 60);
  if (h < 24) return `${h} hour${h > 1 ? "s" : ""} ago`;
  return new Date(iso).toLocaleDateString("en-GB", { day: "numeric", month: "short", year: "numeric" });
}

function targetLabel(target: string): string {
  return target === "all" ? "All batches" : `CSE ${target.slice(2)}`;
}

const emptyForm = { title: "", content: "", category: "Class", target_batch: "", is_urgent: false };

export default function NoticeBoard({ regNo, role, batchLabel }: Props) {
  const [notices, setNotices] = useState<Notice[]>([]);
  const [perms, setPerms] = useState<NoticePermissions | null>(null);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState("");
  const [filter, setFilter] = useState<string>("All");
  const [composing, setComposing] = useState(false);
  const [form, setForm] = useState(emptyForm);
  const [formError, setFormError] = useState("");
  const [posting, setPosting] = useState(false);
  const [flash, setFlash] = useState("");

  // Fetch the feed + "can I post?" from the Go API. `isActive` stops state updates
  // if the user has already left the tab when the response arrives.
  const fetchAll = useCallback((isActive: () => boolean = () => true) => {
    return Promise.all([fetchNotices(), fetchNoticePermissions()])
      .then(([list, p]) => {
        if (!isActive()) return;
        setNotices(list);
        setPerms(p);
        setLoadError("");
        setForm(f => ({ ...f, target_batch: f.target_batch || p.allowed_batches[0] || "" }));
      })
      .catch(err => {
        if (isActive()) setLoadError(err instanceof Error ? err.message : "Could not load notices");
      })
      .finally(() => {
        if (isActive()) setLoading(false);
      });
  }, []);

  useEffect(() => {
    let active = true;
    fetchAll(() => active);
    return () => {
      active = false;
    };
  }, [fetchAll]);

  const load = () => {
    setLoading(true);
    return fetchAll();
  };

  const visible = useMemo(() => {
    if (filter === "All") return notices;
    if (filter === "Urgent") return notices.filter(n => n.is_urgent);
    return notices.filter(n => n.category === filter);
  }, [notices, filter]);

  const urgentCount = notices.filter(n => n.is_urgent).length;
  const isStaff = role === "teacher" || role === "admin";

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setFormError("");
    if (form.title.trim().length < 5) return setFormError("Title must be at least 5 characters.");
    if (form.content.trim().length < 10) return setFormError("Notice text must be at least 10 characters.");
    setPosting(true);
    try {
      await createNotice({ ...form, title: form.title.trim(), content: form.content.trim() });
      setForm({ ...emptyForm, target_batch: perms?.allowed_batches[0] || "" });
      setComposing(false);
      setFlash("Notice published to " + targetLabel(form.target_batch));
      await load();
    } catch (err) {
      setFormError(err instanceof Error ? err.message : "Could not publish notice");
    } finally {
      setPosting(false);
    }
  };

  const remove = async (n: Notice) => {
    if (!window.confirm(`Delete the notice "${n.title}"?`)) return;
    try {
      await deleteNotice(n.id);
      setNotices(list => list.filter(x => x.id !== n.id));
      setFlash("Notice deleted");
    } catch (err) {
      setFlash(err instanceof Error ? err.message : "Could not delete notice");
    }
  };

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 18 }}>
      {/* Header */}
      <div style={{
        background: "#ffffff", border: "1.5px solid #cbd5e1", borderRadius: 14, padding: "18px 22px",
        boxShadow: "0 2px 6px rgba(15,23,42,0.06)", display: "flex", justifyContent: "space-between",
        alignItems: "center", flexWrap: "wrap", gap: 12,
      }}>
        <div>
          <h2 style={{ fontWeight: 800, fontSize: 20, color: "#0f172a" }}>📢 Notice Board</h2>
          <p style={{ color: "#475569", fontSize: 14, fontWeight: 500 }}>
            {isStaff ? "All batches (teacher view)" : `${batchLabel} + department-wide notices`}
            {urgentCount > 0 && <span style={{ color: "#b91c1c", fontWeight: 800 }}> · {urgentCount} urgent</span>}
          </p>
        </div>
        <div style={{ display: "flex", gap: 8, alignItems: "center" }}>
          {perms?.is_cr && (
            <span style={{
              background: "#fefce8", border: "1px solid #fde047", color: "#854d0e",
              padding: "5px 12px", borderRadius: 999, fontSize: 12, fontWeight: 800,
            }}>
              ⭐ Class Representative
            </span>
          )}
          {perms?.can_post && (
            <button id="compose-notice-btn" type="button" className="btn btn-primary"
              onClick={() => { setFormError(""); setComposing(v => !v); }}>
              {composing ? "Cancel" : "＋ Post Notice"}
            </button>
          )}
        </div>
      </div>

      {flash && (
        <div onClick={() => setFlash("")} style={{
          background: "#f0fdf4", border: "1.5px solid #86efac", borderRadius: 10, padding: "10px 14px",
          fontSize: 13, color: "#166534", fontWeight: 700, cursor: "pointer",
        }}>
          ✓ {flash}
        </div>
      )}

      {/* Compose form (only CRs / teachers see this; the Go server checks again anyway) */}
      {composing && perms?.can_post && (
        <form onSubmit={submit} style={{
          background: "#ffffff", border: "1.5px solid #93c5fd", borderRadius: 14, padding: "18px 22px",
          display: "flex", flexDirection: "column", gap: 12,
        }}>
          <div>
            <label className="input-label">Title</label>
            <input id="notice-title" className="input-field" maxLength={150} placeholder="e.g. CSE 250 class test on Sunday"
              value={form.title} onChange={e => setForm({ ...form, title: e.target.value })} />
          </div>
          <div>
            <label className="input-label">Notice</label>
            <textarea id="notice-content" className="input-field" maxLength={2000} rows={4}
              placeholder="Write the details: time, room, what to bring…"
              value={form.content} onChange={e => setForm({ ...form, content: e.target.value })}
              style={{ resize: "vertical", fontFamily: "inherit" }} />
            <span style={{ fontSize: 12, color: "#64748b" }}>{form.content.length}/2000</span>
          </div>
          <div style={{ display: "flex", gap: 12, flexWrap: "wrap" }}>
            <div style={{ flex: 1, minWidth: 160 }}>
              <label className="input-label">Category</label>
              <select className="input-field" value={form.category} onChange={e => setForm({ ...form, category: e.target.value })}>
                {NOTICE_CATEGORIES.map(c => <option key={c}>{c}</option>)}
              </select>
            </div>
            <div style={{ flex: 1, minWidth: 160 }}>
              <label className="input-label">Send to</label>
              <select className="input-field" value={form.target_batch}
                onChange={e => setForm({ ...form, target_batch: e.target.value })}>
                {(perms.allowed_batches || []).map(b => <option key={b} value={b}>{targetLabel(b)}</option>)}
              </select>
            </div>
          </div>
          <label style={{ display: "flex", alignItems: "center", gap: 8, fontSize: 14, fontWeight: 700, color: "#b91c1c" }}>
            <input type="checkbox" checked={form.is_urgent} onChange={e => setForm({ ...form, is_urgent: e.target.checked })} />
            Mark as URGENT (pinned to the top)
          </label>
          {perms.is_cr && (
            <span style={{ fontSize: 12, color: "#64748b" }}>
              As CR you can post only to your own batch. This rule is enforced by the Go server (RBAC), not just this form.
            </span>
          )}
          {formError && <div style={{ color: "#b91c1c", fontSize: 13, fontWeight: 700 }}>✗ {formError}</div>}
          <button type="submit" className="btn btn-primary" disabled={posting}>
            {posting ? "Publishing…" : "Publish Notice"}
          </button>
        </form>
      )}

      {/* Filters */}
      <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
        {["All", "Urgent", ...NOTICE_CATEGORIES].map(f => (
          <button key={f} type="button" onClick={() => setFilter(f)} style={{
            padding: "6px 14px", borderRadius: 999, fontSize: 13, fontWeight: 700, cursor: "pointer",
            border: `1.5px solid ${filter === f ? "#1a5fb4" : "#cbd5e1"}`,
            background: filter === f ? "#1a5fb4" : "#ffffff",
            color: filter === f ? "#ffffff" : "#334155",
          }}>
            {f === "Urgent" ? "🔴 Urgent" : f}
          </button>
        ))}
      </div>

      {/* Feed */}
      {loading ? (
        <div style={{ color: "#475569", fontWeight: 600 }}>Loading notices from the Go API…</div>
      ) : loadError ? (
        <div style={{ background: "#fef2f2", border: "1.5px solid #fca5a5", borderRadius: 10, padding: 14, color: "#b91c1c", fontWeight: 700 }}>
          {loadError} <button type="button" className="btn btn-secondary" onClick={load} style={{ marginLeft: 8 }}>Retry</button>
        </div>
      ) : visible.length === 0 ? (
        <div style={{ color: "#64748b", fontWeight: 600, padding: 20, textAlign: "center" }}>No notices here yet.</div>
      ) : (
        visible.map(n => {
          const c = CATEGORY_COLORS[n.category] || CATEGORY_COLORS.General;
          const canDelete = isStaff || (n.author_reg_no !== "" && n.author_reg_no === regNo);
          return (
            <article key={n.id} style={{
              background: n.is_urgent ? "#fff5f5" : "#ffffff",
              border: `1.5px solid ${n.is_urgent ? "#fca5a5" : "#e2e8f0"}`,
              borderLeft: `5px solid ${n.is_urgent ? "#dc2626" : c.text}`,
              borderRadius: 12, padding: "14px 18px", boxShadow: "0 1px 3px rgba(15,23,42,0.05)",
            }}>
              <div style={{ display: "flex", gap: 6, flexWrap: "wrap", alignItems: "center", marginBottom: 6 }}>
                {n.is_urgent && (
                  <span style={{ background: "#dc2626", color: "#fff", padding: "2px 10px", borderRadius: 999, fontSize: 11, fontWeight: 800 }}>
                    URGENT
                  </span>
                )}
                <span style={{ background: c.bg, border: `1px solid ${c.border}`, color: c.text, padding: "2px 10px", borderRadius: 999, fontSize: 11, fontWeight: 800 }}>
                  {n.category}
                </span>
                <span style={{ background: "#f1f5f9", color: "#475569", padding: "2px 10px", borderRadius: 999, fontSize: 11, fontWeight: 700 }}>
                  {targetLabel(n.target_batch)}
                </span>
                <span style={{ marginLeft: "auto", fontSize: 12, color: "#64748b", fontWeight: 600 }}>{timeAgo(n.created_at)}</span>
              </div>
              <h3 style={{ fontWeight: 800, fontSize: 16, color: "#0f172a", marginBottom: 4 }}>{n.title}</h3>
              {/* React escapes this text, so any HTML in a notice is shown as text, never executed (XSS-safe). */}
              <p style={{ fontSize: 14, color: "#334155", whiteSpace: "pre-wrap", lineHeight: 1.55 }}>{n.content}</p>
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginTop: 10 }}>
                <span style={{ fontSize: 12, color: "#64748b", fontWeight: 600 }}>
                  — {n.author_name || "SUST CSE Office"}
                  {n.author_reg_no ? ` (${n.author_reg_no}, CR)` : ""}
                </span>
                {canDelete && (
                  <button type="button" className="btn btn-ghost" onClick={() => remove(n)}
                    style={{ fontSize: 12, color: "#b91c1c", padding: "4px 10px" }}>
                    Delete
                  </button>
                )}
              </div>
            </article>
          );
        })
      )}
    </div>
  );
}
