import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "SUST CSE Portal | Shahjalal University of Science & Technology",
  description: "Student Academic Portal for Department of Computer Science & Engineering, SUST — Batch 2023–2024",
};

// The site always uses the black theme (white text on black). data-theme="dark"
// switches on the colour map in globals.css; there is no light mode.
export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className="h-full" data-theme="dark">
      <body className="min-h-screen antialiased">{children}</body>
    </html>
  );
}
