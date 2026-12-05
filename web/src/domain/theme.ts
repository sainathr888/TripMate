export const themes = ["light", "dark"] as const;

export type Theme = (typeof themes)[number];

export const parseTheme = (raw: string | undefined): Theme => (raw === "dark" ? "dark" : "light");
