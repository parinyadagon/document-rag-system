import type { Metadata } from "next";
import { APP_NAME } from "@/lib/app-name";
import "@fontsource-variable/noto-sans-thai";
import "./globals.css";

export const metadata: Metadata = {
  title: APP_NAME,
  description: "เลือกเรื่องและค้นหาคำตอบพร้อมแหล่งอ้างอิงจากไฟล์ Markdown",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="th">
      <body className="antialiased">{children}</body>
    </html>
  );
}
