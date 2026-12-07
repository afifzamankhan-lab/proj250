"use client";
// SUST CSE Portal - Admin Panel tabs (Afif Zaman Khan - Day 8)
// Shown inside the Teacher Panel when the logged-in user is an admin.
// Overview: how many users of each role and batch. Users: search every account
// and unlock one that got locked after 5 wrong passwords.
// The Go API checks role "admin" again on every request (RequireRoles).

import React, { useEffect, useState } from "react";
import { AdminOverview, AdminUser, fetchAdminOverview, fetchAdminUsers, unlockUser } from "@/lib/admin";

const card: React.CSSProperties = {
  background: "#ffffff", border: "1px solid #e5e5e5", borderRadius: 4, padding: 20,
  boxShadow: "none",
};

const ROLE_STYLE: Record<string, { bg: string; color: string }> = {
  admin: { bg: "#f2f2f2", color: "#111111" },
  teacher: { bg: "#f2f2f2", color: "#111111" },
  student: { bg: "#f2f2f2", color: "#111111" },
};

function Stat({ label, value, color }: { label: string; value: number; color: string }) {
  return (
    <div style={{ ...card, flex: 1, minWidth: 150 }}>
      <div style={{ fontSize: 12, fontWeight: 700, color: "#737373" }}>{label}</div>
      <div style={{ fontSize: 30, fontWeight: 700, color }}>{value}</div>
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

  if (error) return <div style={{ ...card, color: "#111111", fontWeight: 700 }}>{error}</div>;
  if (!data) return <div style={card}>Loading…</div>;

  const batches = Object.keys(data.students_by_batch).sort();
  const max = Math.max(1, ...batches.map(b => data.students_by_batch[b]));
  return (
    <div>
      <div className="dash-grid" style={{ display: "flex", gap: 14, flexWrap: "wrap", marginBottom: 18 }}>
        <Stat label="Total accounts" value={data.total_users} color="#111111" />
        <Stat label="Students" value={data.by_role.student ?? 0} color="#111111" />
        <Stat label="Teachers" value={data.by_role.teacher ?? 0} color="#111111" />
        <Stat label="Locked accounts" value={data.locked_accounts} color={"#111111"} />
      </div>
      <div style={card}>
        <div style={{ fontWeight: 700, color: "#111111", marginBottom: 12 }}>Students per batch</div>
        {batches.map(b => (
          <div key={b} style={{ display: "flex", alignItems: "center", gap: 10, marginBottom: 8 }}>
            <span style={{ width: 70, fontSize: 13, fontWeight: 700, color: "#525252" }}>CSE {b.slice(2)}</span>
            <div style={{ flex: 1, background: "#f2f2f2", borderRadius: 4, height: 14 }}>
              <div style={{ width: `${(data.students_by_batch[b] / max) * 100}%`, background: "#111111", height: 14, borderRadius: 4 }} />
            </div>
            <span style={{ width: 30, fontSize: 13, fontWeight: 700, color: "#111111", textAlign: "right" }}>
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
      {flash && <div style={{ ...card, marginBottom: 12, color: "#111111", fontWeight: 700 }}>{flash}</div>}
      {error && <div style={{ ...card, marginBottom: 12, color: "#111111", fontWeight: 700 }}>{error}</div>}
      {!users && !error && <div style={card}>Loading…</div>}
      {users && (
        <div style={{ ...card, padding: 0, overflowX: "auto" }}>
          <table style={{ width: "100%", borderCollapse: "collapse", fontSize: 13 }}>
            <thead>
              <tr style={{ background: "#fafafa", textAlign: "left", color: "#525252" }}>
                {["Name", "Reg no / Email", "Role", "Batch", "Status", ""].map(h => (
                  <th key={h} style={{ padding: "10px 14px", fontWeight: 700 }}>{h}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {users.map(u => {
                const rs = ROLE_STYLE[u.role] ?? { bg: "#f2f2f2", color: "#525252" };
                return (
                  <tr key={u.id} style={{ borderTop: "1px solid #e5e5e5" }}>
                    <td style={{ padding: "10px 14px", fontWeight: 700, color: "#111111" }}>{u.name || "—"}</td>
                    <td style={{ padding: "10px 14px", color: "#525252" }}>{u.reg_no || u.email}</td>
                    <td style={{ padding: "10px 14px" }}>
                      <span style={{ background: rs.bg, color: rs.color, padding: "3px 10px", borderRadius: 4, fontWeight: 700, fontSize: 12 }}>
                        {u.role}
                      </span>
                    </td>
                    <td style={{ padding: "10px 14px", color: "#525252" }}>{u.batch ? `CSE ${u.batch.slice(2)}` : "—"}</td>
                    <td style={{ padding: "10px 14px", fontWeight: 700, color: "#111111" }}>
                      {u.locked ? "Locked" : u.failed_attempts > 0 ? `${u.failed_attempts} wrong tries` : "Active"}
                    </td>
                    <td style={{ padding: "10px 14px" }}>
                      {(u.locked || u.failed_attempts > 0) && (
                        <button onClick={() => unlock(u)} style={{
                          background: "#111111", color: "#ffffff", border: "none", borderRadius: 4,
                          padding: "6px 12px", fontWeight: 700, fontSize: 12, cursor: "pointer",
                        }}>Unlock</button>
                      )}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
          <div style={{ padding: "10px 14px", fontSize: 12, color: "#737373" }}>{users.length} account(s)</div>
        </div>
      )}
    </div>
  );
}
