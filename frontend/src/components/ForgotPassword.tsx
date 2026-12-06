"use client";
// SUST CSE Portal - Forgot password with email OTP (Usama - Day 6)

import React, { useState } from "react";
import { forgotPasswordRequest, passwordProblems, resetPasswordRequest } from "@/lib/security";

interface Props {
  initialLogin?: string;
  initialCode?: string; // Afif: filled from the link in the reset email
  onDone: (login: string) => void; // back to the login form after a successful reset
  onCancel: () => void;
}

export default function ForgotPassword({ initialLogin = "", initialCode = "", onDone, onCancel }: Props) {
  const [step, setStep] = useState<"request" | "reset">(initialCode ? "reset" : "request");
  const [login, setLogin] = useState(initialLogin);
  const [otp, setOtp] = useState(initialCode);
  const [pw, setPw] = useState("");
  const [pw2, setPw2] = useState("");
  const [info, setInfo] = useState("");
  const [devOtp, setDevOtp] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const requestCode = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    if (login.trim().length < 3) return setError("Enter your registration number or email.");
    setLoading(true);
    try {
      const res = await forgotPasswordRequest(login.trim());
      setInfo(res.message);
      setDevOtp(res.data?.dev_otp || "");
      setStep("reset");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not send the code");
    } finally {
      setLoading(false);
    }
  };

  const resetPassword = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    if (!/^\d{6}$/.test(otp.trim())) return setError("The code is 6 digits.");
    const problems = passwordProblems(pw);
    if (problems.length) return setError("Password needs " + problems.join(", ") + ".");
    if (pw !== pw2) return setError("The two passwords do not match.");
    setLoading(true);
    try {
      await resetPasswordRequest({ login: login.trim(), otp: otp.trim(), new_password: pw, confirm_password: pw2 });
      onDone(login.trim());
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not reset the password");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 14 }}>
      <div>
        <h3 style={{ fontWeight: 800, fontSize: 18, color: "#0f172a" }}>🔐 Reset your password</h3>
        <p style={{ fontSize: 13, color: "#475569" }}>
          {step === "request"
            ? "We will email a reset link and a 6-digit code to the address on your account. Check Inbox and Spam."
            : initialCode && otp === initialCode
              ? "Your code is filled in from the email link. Choose a new password."
              : "Enter the code from your email and choose a new password."}
        </p>
      </div>

      {step === "request" ? (
        <form onSubmit={requestCode} style={{ display: "flex", flexDirection: "column", gap: 12 }}>
          <div>
            <label className="input-label">Registration Number or Email</label>
            <input id="fp-login" className="input-field" placeholder="e.g. 2023331088" value={login}
              onChange={e => { setError(""); setLogin(e.target.value); }} />
          </div>
          {error && <div style={{ color: "#b91c1c", fontSize: 13, fontWeight: 700 }}>✗ {error}</div>}
          <button type="submit" className="btn btn-primary btn-lg" disabled={loading} style={{ width: "100%" }}>
            {loading ? "Sending…" : "Send reset link"}
          </button>
        </form>
      ) : (
        <form onSubmit={resetPassword} style={{ display: "flex", flexDirection: "column", gap: 12 }}>
          {info && (
            <div style={{ background: "#eff6ff", border: "1px solid #bfdbfe", borderRadius: 10, padding: "8px 12px", fontSize: 13, color: "#1e3a8a", fontWeight: 600 }}>
              {info}
            </div>
          )}
          {devOtp && (
            <div style={{ background: "#fefce8", border: "1px dashed #ca8a04", borderRadius: 10, padding: "8px 12px", fontSize: 13, color: "#854d0e", fontWeight: 700 }}>
              Development mode (no email server configured): your code is <code>{devOtp}</code>. It is also printed in the Go server terminal.
            </div>
          )}
          <div>
            <label className="input-label">6-digit code</label>
            <input id="fp-otp" className="input-field" inputMode="numeric" maxLength={6} placeholder="••••••" value={otp}
              onChange={e => { setError(""); setOtp(e.target.value.replace(/\D/g, "")); }}
              style={{ letterSpacing: "0.4em", fontWeight: 800, fontSize: 18 }} />
          </div>
          <div>
            <label className="input-label">New password</label>
            <input id="fp-pass" className="input-field" type="password" value={pw} onChange={e => { setError(""); setPw(e.target.value); }} />
            <span style={{ fontSize: 12, color: "#64748b" }}>At least 8 characters, with a letter and a digit.</span>
          </div>
          <div>
            <label className="input-label">Confirm new password</label>
            <input id="fp-pass2" className="input-field" type="password" value={pw2} onChange={e => { setError(""); setPw2(e.target.value); }} />
          </div>
          {error && <div style={{ color: "#b91c1c", fontSize: 13, fontWeight: 700 }}>✗ {error}</div>}
          <button type="submit" className="btn btn-primary btn-lg" disabled={loading} style={{ width: "100%" }}>
            {loading ? "Resetting…" : "Reset password"}
          </button>
          <button type="button" className="btn btn-ghost" onClick={() => { setStep("request"); setOtp(""); setError(""); }}
            style={{ fontSize: 13 }}>
            Didn&apos;t get it? Send a new code
          </button>
        </form>
      )}

      <button type="button" className="btn btn-ghost" onClick={onCancel} style={{ fontSize: 13 }}>
        ← Back to login
      </button>
    </div>
  );
}
