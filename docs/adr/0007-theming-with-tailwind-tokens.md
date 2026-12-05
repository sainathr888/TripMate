# ADR 0007: Theming with Tailwind v4 semantic tokens

## Status
Accepted

## Decision
- Tailwind v4 (`@tailwindcss/postcss`). `app/globals.css` resets the default palette (`--color-*: initial`) and defines **semantic tokens**: `surface`, `panel`, `ink`, `muted`, `line`, `accent`, `on-accent`, `danger`, plus `radius-card`.
- Themes override the same tokens under `[data-theme="dark"]`. Components never branch on the theme; they only use tokens.
- The theme comes from a cookie, read in `app/layout.tsx` and set by a server action. It's rendered on the server, so there's no flash and no effects. The switcher sits behind the `theme-switcher` flag.
- ESLint bans inline `style`, arbitrary colours (`bg-[#fff]`) and raw palette classes (`bg-red-500`). Because the palette is reset, a raw palette class wouldn't compile anyway.

## Consequences
A new colour means a new token, reviewed once, instead of ad-hoc values spread across components.
