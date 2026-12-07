// phone e "Add to Home Screen" korle ei nam ar icon dekhay (Afif Zaman Khan, 2023331020)
import type { MetadataRoute } from "next";

export default function manifest(): MetadataRoute.Manifest {
  return {
    name: "SUST CSE Management System",
    short_name: "SUST CSE",
    description: "Routine, attendance, notices and results for CSE 23",
    start_url: "/",
    display: "standalone",
    background_color: "#0d0d0d",
    theme_color: "#0d0d0d",
    icons: [
      { src: "/brand/icon-192.png", sizes: "192x192", type: "image/png" },
      { src: "/brand/icon-512.png", sizes: "512x512", type: "image/png" },
    ],
  };
}
