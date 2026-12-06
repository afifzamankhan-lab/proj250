"use client";
// SUST CSE Portal - Admin Panel tabs (Afif Zaman Khan - Day 8)
// Shown inside the Teacher Panel when the logged-in user is an admin.
// Overview: how many users of each role and batch. Users: search every account
// and unlock one that got locked after 5 wrong passwords.
// The Go API checks role "admin" again on every request (RequireRoles).

import React, { useEffect, useState } from "react";
import { AdminOverview, AdminUser, fetchAdminOverview, fetchAdminUsers, unlockUser } from "@/lib/admin";

const card: React.CSSProperties = {
  background: "#ffffff", border: "1.5px solid #e2e8f0", borderRadius: 14, padding: 20,
  boxShadow: "0 1px 3px rgba(15,23,42,0.05)",
};

const ROLE_STYLE: Record<string, { bg: string; color: string }> = {
  admin: { bg: "#fef2f2", color: "#b91c1c" },
  teacher: { bg: "#f5f3ff", color: "#6d28d9" },
  student: { bg: "#eff6ff", color: "#1a5fb4" },
};

function Stat({ label, value, color }: { label: string; value: number; color: string }) {
  return (
    <div style={{ ...card, flex: 1, minWidth: 150 }}>
      <div style={{ fontSize: 12, fontWeight: 800, color: "#64748b" }}>{label}</div>
      <div style={{ fontSize: 30, fontWeight: 900, color }}>{value}</div>
    </div>
  );
}

export function AdminOverviewTab() {
  const [data, setData] = useState<AdminOverview | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    fetchAdminOverview()
      .then(setData)
      .catch(err => setError(err instanceof Error ? err.message : "Could not load the overview"));
  }, []);

  if (error) return <div style={{ ...card, color: "#b91c1c", fontWeight: 700 }}>{error}</div>;
  if (!data) return <div style={card}>Loading…</div>;

  const batches = Object.keys(data.students_by_batch).sort();
  const max = Math.max(1, ...batches.map(b => data.students_by_batch[b]));
  return (
    <div>
      <div className="dash-grid" style={{ display: "flex", gap: 14, flexWrap: "wrap", marginBottom: 18 }}>
        <Stat label="Total accounts" value={data.total_users} color="#0f172a" />
        <Stat label="Students" value={data.by_role.student ?? 0} color="#1a5fb4" />
        <Stat label="Teachers" value={data.by_role.teacher ?? 0} color="#6d28d9" />
        <Stat label="Locked accounts" value={data.locked_accounts} color={data.locked_accounts ? "#b91c1c" : "#166534"} />
      </div>
      <div style={card}>
        <div style={{ fontWeight: 800, color: "#0f172a", marginBottom: 12 }}>Students per batch</div>
        {batches.map(b => (
          <div key={b} style={{ display: "flex", alignItems: "center", gap: 10, marginBottom: 8 }}>
            <span style={{ width: 70, fontSize: 13, fontWeight: 700, color: "#334155" }}>CSE {b.slice(2)}</span>
            <div style={{ flex: 1, background: "#f1f5f9", borderRadius: 6, height: 14 }}>
              <div style={{ width: `${(data.students_by_batch[b] / max) * 100}%`, background: "#1a5fb4", height: 14, borderRadius: 6 }} />
            </div>
            <span style={{ width: 30, fontSize: 13, fontWeight: 800, color: "#0f172a", textAlign: "right" }}>
              {data.students_by_batch[b]}
            </span>
          </div>
        ))}
      </div>
    </div>
  );
}

export function AdminUsersTab() {
  const [role, setRole] = useState("");
  const [batch, setBatch] = useState("");
  const [q, setQ] = useState("");
  const [users, setUsers] = useState<AdminUser[] | null>(null);
  const [error, setError] = useState("");
  const [flash, setFlash] = useState("");
  const [reload, setReload] = useState(0);

  useEffect(() => {
    let active = true;
    const t = setTimeout(() => {
      fetchAdminUsers({ role, batch, q })
        .then(list => active && (setUsers(list), setError("")))
        .catch(err => active && setError(err instanceof Error ? err.message : "Could not load users"));
    }, 250); // wait until the admin stops typing
    return () => {
      active = false;
      clearTimeout(t);
    };
  }, [role, batch, q, reload]);

  const unlock = async (u: AdminUser) => {
    try {
      await unlockUser(u.id);
      setFlash(`${u.name || u.email} can log in again.`);
      setReload(n => n + 1);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not unlock the account");
    }
  };

  return (
    <div>
      <div style={{ ...card, marginBottom: 14, display: "flex", gap: 10, flexWrap: "wrap" }}>
        <input className="input-field" style={{ flex: 2, minWidth: 200 }} placeholder="Search name, email or reg no"
          value={q} onChange={e => setQ(e.target.value)} />
        <select className="input-field" style={{ flex: 1, minWidth: 130 }} value={role} onChange={e => setRole(e.target.value)}>
          <option value="">All roles</option>
          <option value="student">Students</option>
          <option value="teacher">Teachers</option>
          <option value="admin">Admins</option>
        </select>
        <select className="input-field" style={{ flex: 1, minWidth: 130 }} value={batch} onChange={e => setBatch(e.target.value)}>
          <option value="">All batches</option>
          {["2021", "2022", "2023", "2024", "2025"].map(b => <option key={b} value={b}>CSE {b.slice(2)}</option>)}
        </select>
      </div>
      {flash && <div style={{ ...card, marginBottom: 12, color: "#166534", fontWeight: 700 }}>✅ {flash}</div>}
      {error && <div style={{ ...card, marginBottom: 12, color: "#b91c1c", fontWeight: 700 }}>{error}</div>}
      {!users && !error && <div style={card}>Loading…</div>}
      {users && (
        <div style={{ ...card, padding: 0, overflowX: "auto" }}>
          <table style={{ width: "100%", borderCollapse: "collapse", fontSize: 13 }}>
            <thead>
              <tr style={{ background: "#f8fafc", textAlign: "left", color: "#475569" }}>
                {["Name", "Reg no / Email", "Role", "Batch", "Status", ""].map(h => (
                  <th key={h} style={{ padding: "10px 14px", fontWeight: 800 }}>{h}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {users.map(u => {
                const rs = ROLE_STYLE[u.role] ?? { bg: "#f1f5f9", color: "#334155" };
                return (
                  <tr key={u.id} style={{ borderTop: "1px solid #e2e8f0" }}>
                    <td style={{ padding: "10px 14px", fontWeight: 700, color: "#0f172a" }}>{u.name || "—"}</td>
                    <td style={{ padding: "10px 14px", color: "#334155" }}>{u.reg_no || u.email}</td>
                    <td style={{ padding: "10px 14px" }}>
                      <span style={{ background: rs.bg, color: rs.color, padding: "3px 10px", borderRadius: 999, fontWeight: 800, fontSize: 12 }}>
                        {u.role}
                      </span>
                    </td>
                    <td style={{ padding: "10px 14px", color: "#334155" }}>{u.batch ? `CSE ${u.batch.slice(2)}` : "—"}</td>
                    <td style={{ padding: "10px 14px", fontWeight: 700, color: u.locked ? "#b91c1c" : "#166534" }}>
                      {u.locked ? "🔒 Locked" : u.failed_attempts > 0 ? `${u.failed_attempts} wrong tries` : "Active"}
                    </td>
                    <td style={{ padding: "10px 14px" }}>
                      {(u.locked || u.failed_attempts > 0) && (
                        <button onClick={() => unlock(u)} style={{
                          background: "#1a5fb4", color: "#fff", border: "none", borderRadius: 8,
                          padding: "6px 12px", fontWeight: 800, fontSize: 12, cursor: "pointer",
                        }}>Unlock</button>
                      )}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
          <div style={{ padding: "10px 14px", fontSize: 12, color: "#64748b" }}>{users.length} account(s)</div>
        </div>
      )}
    </div>
  );
}
