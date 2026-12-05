import { getShortestPaths, getSimplePaths } from "@xstate/graph";
import { describe, expect, it } from "vitest";
import { initialTripStatus, tripStatuses } from "./lifecycle.gen";
import { tripMachine } from "./machine";
import { applyEvent, parseEvent, type Trip } from "./trip";

const start: Trip = { id: "t1", name: "Goa", status: initialTripStatus, version: 1 };

const replay = (events: readonly string[]): Trip =>
  events.reduce((trip, raw) => {
    const event = parseEvent(raw);
    const next = event.ok ? applyEvent(trip, event.value) : event;
    expect(next.ok).toBe(true);
    return next.ok ? next.value : trip;
  }, start);

describe("statechart model", () => {
  it("every declared status is reachable from the initial status", () => {
    const reached = getShortestPaths(tripMachine).map((path) => path.state.value);
    expect([...reached].sort()).toEqual([...tripStatuses].sort());
  });

  it("the domain agrees with the statechart along every simple path", () => {
    const paths = getSimplePaths(tripMachine);
    expect(paths.length).toBeGreaterThan(tripStatuses.length);
    paths.forEach((path) => {
      const events = path.steps.map((step) => step.event.type).filter((type) => !type.startsWith("xstate."));
      const trip = replay(events);
      expect(trip.status).toBe(path.state.value);
      expect(trip.version).toBe(start.version + events.length);
    });
  });
});
