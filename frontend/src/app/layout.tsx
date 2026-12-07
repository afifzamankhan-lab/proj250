import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "SUST CSE Portal | Shahjalal University of Science & Technology",
  description: "Student Academic Portal for Department of Computer Science & Engineering, SUST — Batch 2023–2024",
};

// site sob shomoy kalo theme (kalo te shada lekha). data-theme="dark"
// globals.css er color map chalu kore; light mode nai.
export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className="h-full" data-theme="dark">
      <body className="min-h-screen antialiased">{children}</body>
    </html>
  );
}
