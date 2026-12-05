import fc from "fast-check";
import { describe, expect, it } from "vitest";
import { parseTheme, themes } from "./theme";

describe("parseTheme", () => {
  it("round-trips every known theme", () => {
    themes.forEach((theme) => {
      expect(parseTheme(theme)).toBe(theme);
    });
  });

  it("falls back to light for anything else", () => {
    fc.assert(
      fc.property(
        fc.option(fc.string().filter((raw) => raw !== "dark"), { nil: undefined }),
        (raw) => parseTheme(raw) === "light",
      ),
    );
  });
});
