"use client";
// SUST CSE Portal - Account settings & security (Usama - Day 6)

import React, { useState } from "react";
import { changePasswordRequest, passwordProblems } from "@/lib/security";

interface Props {
  email: string;
  regNo: string;
  authProvider: string;
  onLoggedOutEverywhere: () => void; // the Go server revokes all sessions after a password change
}

const SECURITY_FEATURES: { title: string; detail: string }[] = [
  { title: "Bcrypt password hashing", detail: "Your password is stored only as a bcrypt hash; nobody (not even admins) can read it." },
  { title: "Short-lived JWT + refresh token rotation", detail: "Access tokens expire in 15 minutes; refresh tokens are single-use and stored as SHA-256 hashes." },
  { title: "Account lockout", detail: "5 wrong passwords lock the account for 15 minutes." },
  { title: "Token-bucket rate limiter (Go)", detail: "Login, sign-up and reset endpoints allow 5 requests per minute per IP." },
  { title: "Email OTP password reset", detail: "6-digit code, valid 10 minutes, 5 tries, stored as an HMAC-SHA256 hash and usable once." },
];

export default function AccountSettings({ email, regNo, authProvider, onLoggedOutEverywhere }: Props) {
  const [oldPw, setOldPw] = useState("");
  const [pw, setPw] = useState("");
  const [pw2, setPw2] = useState("");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  const [done, setDone] = useState(false);

  const problems = pw ? passwordProblems(pw) : [];

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    if (!oldPw) return setError("Enter your current password.");
    if (problems.length) return setError("New password needs " + problems.join(", ") + ".");
    if (pw !== pw2) return setError("The two new passwords do not match.");
    if (pw === oldPw) return setError("The new password must be different from the current one.");
    setSaving(true);
    try {
      await changePasswordRequest(oldPw, pw);
      setDone(true);
      setTimeout(onLoggedOutEverywhere, 2500);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not change the password");
    } finally {
      setSaving(false);
    }
  };

  const card: React.CSSProperties = {
    background: "#ffffff", border: "1.5px solid #cbd5e1", borderRadius: 14, padding: "18px 22px",
    boxShadow: "0 2px 6px rgba(15,23,42,0.06)",
  };

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 18 }}>
      <div style={card}>
        <h2 style={{ fontWeight: 800, fontSize: 20, color: "#0f172a" }}>🛡️ Account &amp; Security</h2>
        <p style={{ color: "#475569", fontSize: 14, fontWeight: 500 }}>
          {regNo} · {email} · signed in with {authProvider === "google" ? "Google" : "password"}
        </p>
      </div>

      <div style={card}>
        <h3 style={{ fontWeight: 800, fontSize: 16, color: "#0f172a", marginBottom: 10 }}>Change password</h3>
        {authProvider === "google" && (
          <p style={{ fontSize: 13, color: "#475569", marginBottom: 10 }}>
            You signed up with Google, so you have no password yet. Use <b>Forgot password</b> on the login page to set one by email code.
          </p>
        )}
        {done ? (
          <div style={{ background: "#f0fdf4", border: "1.5px solid #86efac", borderRadius: 10, padding: "10px 14px", color: "#166534", fontWeight: 700 }}>
            ✓ Password changed. For safety you are being logged out of every device; please log in again.
          </div>
        ) : (
          <form onSubmit={submit} style={{ display: "flex", flexDirection: "column", gap: 12, maxWidth: 420 }}>
            <div>
              <label className="input-label">Current password</label>
              <input id="cp-old" className="input-field" type="password" value={oldPw} onChange={e => { setError(""); setOldPw(e.target.value); }} />
            </div>
            <div>
              <label className="input-label">New password</label>
              <input id="cp-new" className="input-field" type="password" value={pw} onChange={e => { setError(""); setPw(e.target.value); }} />
              <span style={{ fontSize: 12, color: pw && problems.length === 0 ? "#166534" : "#64748b", fontWeight: 600 }}>
                {pw && problems.length === 0 ? "✓ Strong enough" : "At least 8 characters, with a letter and a digit."}
              </span>
            </div>
            <div>
              <label className="input-label">Confirm new password</label>
              <input id="cp-new2" className="input-field" type="password" value={pw2} onChange={e => { setError(""); setPw2(e.target.value); }} />
            </div>
            {error && <div style={{ color: "#b91c1c", fontSize: 13, fontWeight: 700 }}>✗ {error}</div>}
            <button type="submit" className="btn btn-primary" disabled={saving || authProvider === "google"}>
              {saving ? "Updating…" : "Update password"}
            </button>
          </form>
        )}
      </div>

      <div style={card}>
        <h3 style={{ fontWeight: 800, fontSize: 16, color: "#0f172a", marginBottom: 10 }}>How your account is protected</h3>
        <ul style={{ display: "flex", flexDirection: "column", gap: 10, listStyle: "none", padding: 0 }}>
          {SECURITY_FEATURES.map(f => (
            <li key={f.title} style={{ display: "flex", gap: 10 }}>
              <span style={{ color: "#16a34a", fontWeight: 900 }}>✓</span>
              <div>
                <div style={{ fontWeight: 700, fontSize: 14, color: "#0f172a" }}>{f.title}</div>
                <div style={{ fontSize: 13, color: "#475569" }}>{f.detail}</div>
              </div>
            </li>
          ))}
        </ul>
      </div>
    </div>
  );
}
