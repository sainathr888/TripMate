import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { err, ok } from "../domain/result";
import type { Trip } from "../domain/trip/trip";
import { TripBoard, type TripBoardActions } from "./TripBoard";

const draft: Trip = { id: "t1", name: "Goa", status: "draft", version: 1 };

const actions = (overrides: Partial<TripBoardActions> = {}): TripBoardActions => ({
  create: vi.fn((name: string) => Promise.resolve(ok({ id: "t2", name, status: "draft" as const, version: 1 }))),
  transition: vi.fn((trip: Trip) => Promise.resolve(ok({ ...trip, status: "planned" as const, version: 2 }))),
  ...overrides,
});

describe("TripBoard", () => {
  it("offers exactly the statechart's available events per trip", () => {
    render(<TripBoard initialTrips={[draft, { ...draft, id: "t3", name: "Done", status: "completed" }]} actions={actions()} />);
    const goa = screen.getByRole("listitem", { name: "Goa" });
    expect(within(goa).getAllByRole("button").map((b) => b.textContent)).toEqual(["plan", "cancel"]);
    expect(within(screen.getByRole("listitem", { name: "Done" })).queryAllByRole("button")).toEqual([]);
  });

  it("creates a trip and appends it", async () => {
    const a = actions();
    render(<TripBoard initialTrips={[]} actions={a} />);
    await userEvent.type(screen.getByLabelText("Trip name"), "Kyoto");
    await userEvent.click(screen.getByRole("button", { name: "Create" }));
    expect(await screen.findByRole("listitem", { name: "Kyoto" })).toBeInTheDocument();
    expect(a.create).toHaveBeenCalledWith("Kyoto");
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("shows a readable error when creation fails", async () => {
    render(
      <TripBoard
        initialTrips={[]}
        actions={actions({ create: () => Promise.resolve(err({ kind: "invalid_name", length: 0 })) })}
      />,
    );
    await userEvent.click(screen.getByRole("button", { name: "Create" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("Trip name must be 1-120 characters");
  });

  it("applies a transition and re-renders the new status", async () => {
    const a = actions();
    render(<TripBoard initialTrips={[draft]} actions={a} />);
    await userEvent.click(screen.getByRole("button", { name: "plan" }));
    expect(await screen.findByText("planned")).toBeInTheDocument();
    expect(a.transition).toHaveBeenCalledWith(draft, "plan");
  });

  it("reports conflicts from the server", async () => {
    render(
      <TripBoard
        initialTrips={[draft]}
        actions={actions({ transition: () => Promise.resolve(err({ kind: "version_conflict" })) })}
      />,
    );
    await userEvent.click(screen.getByRole("button", { name: "cancel" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("changed elsewhere");
    expect(screen.getByTestId("status")).toHaveTextContent("draft");
  });
});
