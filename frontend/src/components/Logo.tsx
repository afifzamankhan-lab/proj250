// SUST CSE Management System er logo (Afif Zaman Khan, 2023331020)
// ek jaygay logo, sob page eta use kore. icon ta public/brand/ theke ashe,
// width = height deya, tai icon er shape (square) kokhono bheshe na.
// lekha gula #111111 / #737373 diye, globals.css dark theme e egula shada/dhushor kore.
import Image from "next/image";

type Props = {
  size?: number; // icon koto px
  layout?: "icon" | "row" | "stacked"; // shudhu icon, pashe lekha, ba niche lekha
  title?: string;
  subtitle?: string;
};

export default function Logo({ size = 36, layout = "row", title = "SUST CSE", subtitle = "Management System" }: Props) {
  const icon = (
    <Image
      src={size > 96 ? "/brand/icon-512.png" : "/brand/icon-192.png"}
      alt="SUST CSE logo"
      width={size}
      height={size}
      unoptimized
      style={{ width: size, height: size, flexShrink: 0, display: "block" }}
    />
  );
  if (layout === "icon") return icon;

  if (layout === "stacked") {
    return (
      <div style={{ display: "flex", flexDirection: "column", alignItems: "center", gap: 8, textAlign: "center" }}>
        {icon}
        <div>
          <div style={{ color: "#111111", fontWeight: 700, fontSize: Math.round(size * 0.3), lineHeight: 1.15 }}>{title}</div>
          {subtitle && <div style={{ color: "#737373", fontSize: 13, marginTop: 2 }}>{subtitle}</div>}
        </div>
      </div>
    );
  }

  return (
    <div style={{ display: "flex", alignItems: "center", gap: 10, minWidth: 0 }}>
      {icon}
      <div style={{ minWidth: 0 }}>
        <div style={{ color: "#111111", fontWeight: 600, fontSize: 15, lineHeight: 1.2, whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis" }}>{title}</div>
        {subtitle && <div style={{ color: "#737373", fontSize: 12, lineHeight: 1.3, whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis" }}>{subtitle}</div>}
      </div>
    </div>
  );
}
