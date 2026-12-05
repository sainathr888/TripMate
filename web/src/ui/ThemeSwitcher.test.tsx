import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { ThemeSwitcher } from "./ThemeSwitcher";

describe("ThemeSwitcher", () => {
  it("marks the current theme and selects another", async () => {
    const onSelect = vi.fn(() => Promise.resolve());
    render(<ThemeSwitcher current="light" onSelect={onSelect} />);
    expect(screen.getByRole("button", { name: "light" })).toHaveAttribute("aria-pressed", "true");
    expect(screen.getByRole("button", { name: "dark" })).toHaveAttribute("aria-pressed", "false");
    await userEvent.click(screen.getByRole("button", { name: "dark" }));
    expect(onSelect).toHaveBeenCalledWith("dark");
  });
});
