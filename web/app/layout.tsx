import type { Metadata } from "next";
import type { ReactNode } from "react";
import { ThemeSwitcher } from "../src/ui/ThemeSwitcher";
import { setThemeAction } from "./actions";
import { currentTheme, featureFlags } from "./composition";
import "./globals.css";

export const metadata: Metadata = {
  title: "TripMate",
  description: "Plan trips together",
};

export default async function RootLayout({ children }: { readonly children: ReactNode }) {
  const [theme, flags] = await Promise.all([currentTheme(), featureFlags()]);
  return (
    <html lang="en" data-theme={theme}>
      <body className="min-h-screen bg-surface font-sans text-ink antialiased">
        <header className="mx-auto flex max-w-3xl items-center justify-between px-6 pt-6">
          <span className="text-lg font-semibold">TripMate</span>
          {flags.themeSwitcher ? <ThemeSwitcher current={theme} onSelect={setThemeAction} /> : null}
        </header>
        {children}
      </body>
    </html>
  );
}
