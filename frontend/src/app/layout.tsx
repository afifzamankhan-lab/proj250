import type { Metadata } from "next";
import "./globals.css";
import ThemeToggle from "@/components/ThemeToggle";

// Day 8 (Afif): runs before the page paints. Uses the saved choice, otherwise the
// phone/laptop setting (prefers-color-scheme). It is a fixed string we wrote, no user input.
const themeScript = `try{var t=localStorage.getItem("sust-theme");if(t!=="light"&&t!=="dark"){t=matchMedia("(prefers-color-scheme: dark)").matches?"dark":"light"}document.documentElement.dataset.theme=t}catch(e){}`;

export const metadata: Metadata = {
  title: "SUST CSE Portal | Shahjalal University of Science & Technology",
  description: "Student Academic Portal for Department of Computer Science & Engineering, SUST — Batch 2023–2024",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className="h-full" suppressHydrationWarning>
      <head>
        <script dangerouslySetInnerHTML={{ __html: themeScript }} />
        <link rel="preconnect" href="https://fonts.googleapis.com" />
        <link rel="preconnect" href="https://fonts.gstatic.com" crossOrigin="anonymous" />
        <link
          href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700;800;900&display=swap"
          rel="stylesheet"
        />
      </head>
      <body className="min-h-screen bg-white text-gray-900 antialiased font-inter">
        {children}
        <ThemeToggle />
      </body>
    </html>
  );
}
