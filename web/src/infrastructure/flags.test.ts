import { describe, expect, it } from "vitest";
import { evaluateFlags, defaultFlags } from "../application/flags.gen";
import { parseFlagOverrides, toInMemoryConfig } from "./flags";

describe("parseFlagOverrides", () => {
  it("treats missing or blank input as no overrides", async () => {
    expect(await parseFlagOverrides(undefined)).toEqual({ ok: true, value: {} });
    expect(await parseFlagOverrides("  ")).toEqual({ ok: true, value: {} });
  });

  it("accepts known boolean flags", async () => {
    expect(await parseFlagOverrides('{"theme-switcher": true}')).toEqual({
      ok: true,
      value: { "theme-switcher": true },
    });
  });

  it("ignores flags that belong to other surfaces", async () => {
    expect(await parseFlagOverrides('{"trip-creation": false, "theme-switcher": true}')).toEqual({
      ok: true,
      value: { "theme-switcher": true },
    });
  });

  it.each([
    ["[", "not valid JSON"],
    ["[true]", "JSON object"],
    ["null", "JSON object"],
    ['{"theme-swticher": true}', "unknown flag"],
    ['{"theme-switcher": "yes"}', "true or false"],
    ['{"trip-creation": null}', "true or false"],
  ])("rejects %s", async (raw, message) => {
    const result = await parseFlagOverrides(raw);
    expect(result.ok ? "" : result.error).toContain(message);
  });
});

describe("toInMemoryConfig", () => {
  it("maps each override to a single-variant flag", () => {
    expect(toInMemoryConfig({ "theme-switcher": false })).toEqual({
      "theme-switcher": { variants: { value: false }, defaultVariant: "value", disabled: false },
    });
  });
});

describe("evaluateFlags", () => {
  it("asks the client for every flag with its spec default", async () => {
    const asked: string[] = [];
    const flags = await evaluateFlags({
      getBooleanValue: (key, fallback) => {
        asked.push(key);
        return Promise.resolve(!fallback);
      },
    });
    expect(asked).toEqual(["theme-switcher"]);
    expect(flags.themeSwitcher).toBe(!defaultFlags.themeSwitcher);
  });
});
