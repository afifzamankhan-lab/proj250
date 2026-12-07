import type { Metadata, Viewport } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "SUST CSE Management System",
  description: "Routine, attendance, notices, results and CR panel for CSE 23 (3/1), Department of Computer Science & Engineering, SUST",
  applicationName: "SUST CSE Management System",
};

// mobile e browser er upor er bar kalo thake, site er shathe mile
export const viewport: Viewport = { themeColor: "#0d0d0d" };

// site sob shomoy kalo theme (kalo te shada lekha). data-theme="dark"
// globals.css er color map chalu kore; light mode nai.
export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className="h-full" data-theme="dark">
      <body className="min-h-screen antialiased">{children}</body>
    </html>
  );
}
