"use client";

import { useTransition } from "react";
import { themes, type Theme } from "../domain/theme";

type ThemeSwitcherProps = {
  readonly current: Theme;
  readonly onSelect: (theme: Theme) => Promise<void>;
};

export function ThemeSwitcher({ current, onSelect }: ThemeSwitcherProps) {
  const [pending, startTransition] = useTransition();
  return (
    <div role="group" aria-label="Theme" className="flex gap-1 rounded-card border border-line p-1">
      {themes.map((theme) => (
        <button
          key={theme}
          type="button"
          aria-pressed={theme === current}
          disabled={pending}
          className="rounded-card px-3 py-1 text-sm text-muted aria-pressed:bg-accent aria-pressed:text-on-accent"
          onClick={() => {
            startTransition(async () => {
              await onSelect(theme);
            });
          }}
        >
          {theme}
        </button>
      ))}
    </div>
  );
}
