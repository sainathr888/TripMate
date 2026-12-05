import { describe, expect, it, vi } from "vitest";
import { err, ok } from "../domain/result";
import type { Trip } from "../domain/trip/trip";
import {
  createTrip,
  describeError,
  listTrips,
  replaceTrip,
  transitionTrip,
  type AppError,
  type TripGateway,
} from "./trips";

const draft: Trip = { id: "t1", name: "Goa", status: "draft", version: 1 };
const planned: Trip = { ...draft, status: "planned", version: 2 };

const gateway = (overrides: Partial<TripGateway> = {}): TripGateway => ({
  list: vi.fn(() => Promise.resolve(ok([draft]))),
  create: vi.fn(() => Promise.resolve(ok(draft))),
  transition: vi.fn(() => Promise.resolve(ok(planned))),
  ...overrides,
});

describe("trip use cases", () => {
  it("lists trips through the gateway", async () => {
    expect(await listTrips(gateway())).toEqual(ok([draft]));
  });

  it("creates a trip with the normalised name", async () => {
    const g = gateway();
    expect(await createTrip(g, "  Goa ")).toEqual(ok(draft));
    expect(g.create).toHaveBeenCalledWith("Goa");
  });

  it("rejects invalid names before calling the gateway", async () => {
    const g = gateway();
    expect(await createTrip(g, " ")).toEqual(err({ kind: "invalid_name", length: 0 }));
    expect(g.create).not.toHaveBeenCalled();
  });

  it("sends legal transitions with the expected version", async () => {
    const g = gateway();
    expect(await transitionTrip(g, draft, "plan")).toEqual(ok(planned));
    expect(g.transition).toHaveBeenCalledWith("t1", "plan", 1);
  });

  it("rejects illegal transitions before calling the gateway", async () => {
    const g = gateway();
    expect(await transitionTrip(g, draft, "complete")).toEqual(
      err({ kind: "invalid_transition", from: "draft", event: "complete" }),
    );
    expect(g.transition).not.toHaveBeenCalled();
  });

  it("replaces only the matching trip", () => {
    const other: Trip = { ...draft, id: "t2" };
    expect(replaceTrip([draft, other], planned)).toEqual([planned, other]);
  });

  it("describes every error kind", () => {
    const errors: readonly AppError[] = [
      { kind: "invalid_name", length: 0 },
      { kind: "invalid_transition", from: "draft", event: "complete" },
      { kind: "unknown_status", raw: "x" },
      { kind: "unknown_event", raw: "y" },
      { kind: "not_found" },
      { kind: "version_conflict" },
      { kind: "rejected", code: "bad_request", message: "nope" },
      { kind: "unavailable", message: "down" },
    ];
    const messages = errors.map(describeError);
    expect(new Set(messages).size).toBe(errors.length);
    expect(messages[6]).toBe("bad_request: nope");
  });
});
