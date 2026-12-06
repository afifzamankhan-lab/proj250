"use client";
// SUST CSE Portal - Light / dark mode switch (Afif Zaman Khan - Day 8)
// The choice is saved in localStorage. The small script in layout.tsx applies it
// before the page paints, so there is no white flash when dark mode is on.

import React, { useEffect, useState } from "react";

type Theme = "light" | "dark";

export default function ThemeToggle() {
  const [theme, setTheme] = useState<Theme | null>(null);

  // Work out the theme again after React has loaded (only runs in the browser):
  // saved choice first, otherwise the phone/laptop setting. React can drop the
  // attribute that layout.tsx set, so we put it back on <html> here.
  useEffect(() => {
    let saved: string | null = null;
    try {
      saved = localStorage.getItem("sust-theme");
    } catch {
      /* private mode */
    }
    const t: Theme = saved === "dark" || saved === "light"
      ? saved
      : window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
    document.documentElement.dataset.theme = t;
    const id = requestAnimationFrame(() => setTheme(t));
    return () => cancelAnimationFrame(id);
  }, []);

  const toggle = () => {
    const next: Theme = theme === "dark" ? "light" : "dark";
    document.documentElement.dataset.theme = next;
    try {
      localStorage.setItem("sust-theme", next);
    } catch {
      /* private mode: just don't remember it */
    }
    setTheme(next);
  };

  if (!theme) return null;
  return (
    <button
      onClick={toggle}
      aria-label={theme === "dark" ? "Switch to light mode" : "Switch to dark mode"}
      title={theme === "dark" ? "Light mode" : "Dark mode"}
      style={{
        position: "fixed", right: 18, bottom: 18, zIndex: 100, width: 46, height: 46, borderRadius: "50%",
        border: "1.5px solid #cbd5e1", background: "#ffffff", fontSize: 20, cursor: "pointer",
        boxShadow: "0 4px 14px rgba(15,23,42,0.18)",
      }}
    >
      {theme === "dark" ? "☀️" : "🌙"}
    </button>
  );
}
