import type { Metadata } from "next";
import { APP_NAME } from "@/lib/app-name";
import "@fontsource-variable/noto-sans-thai";
import "./globals.css";

export const metadata: Metadata = {
  title: APP_NAME,
  description: "Choose a knowledge base and get answers with citations from your Markdown files.",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="en">
      <body className="antialiased">{children}</body>
    </html>
  );
}
