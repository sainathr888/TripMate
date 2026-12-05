import fc from "fast-check";
import { describe, expect, it } from "vitest";
import { initialTripStatus, tripEvents, tripStatuses, type TripEvent } from "./lifecycle.gen";
import {
  applyEvent,
  availableEvents,
  isFinal,
  maxNameLength,
  nextStatus,
  parseEvent,
  parseName,
  parseStatus,
  type Trip,
} from "./trip";

const draft: Trip = { id: "t1", name: "Goa", status: initialTripStatus, version: 1 };

const replay = (events: readonly TripEvent[]): Trip =>
  events.reduce((trip, event) => {
    const next = applyEvent(trip, event);
    return next.ok ? next.value : trip;
  }, draft);

describe("parseName", () => {
  it("trims and accepts names within bounds", () => {
    expect(parseName("  Goa  ")).toEqual({ ok: true, value: "Goa" });
    expect(parseName("é".repeat(maxNameLength)).ok).toBe(true);
  });

  it("rejects empty and oversized names with their length", () => {
    expect(parseName("   ")).toEqual({ ok: false, error: { kind: "invalid_name", length: 0 } });
    expect(parseName("x".repeat(maxNameLength + 1))).toEqual({
      ok: false,
      error: { kind: "invalid_name", length: maxNameLength + 1 },
    });
  });

  it("is idempotent", () => {
    fc.assert(
      fc.property(fc.string(), (raw) => {
        const once = parseName(raw);
        return !once.ok || JSON.stringify(parseName(once.value)) === JSON.stringify(once);
      }),
    );
  });
});

describe("parseStatus and parseEvent", () => {
  it("accept every declared value and reject anything else", () => {
    tripStatuses.forEach((status) => {
      expect(parseStatus(status)).toEqual({ ok: true, value: status });
    });
    tripEvents.forEach((event) => {
      expect(parseEvent(event)).toEqual({ ok: true, value: event });
    });
    expect(parseStatus("archived")).toEqual({ ok: false, error: { kind: "unknown_status", raw: "archived" } });
    expect(parseEvent("delete")).toEqual({ ok: false, error: { kind: "unknown_event", raw: "delete" } });
  });
});

describe("applyEvent", () => {
  it("returns a new trip with the next status and bumped version", () => {
    const planned = applyEvent(draft, "plan");
    expect(planned).toEqual({ ok: true, value: { ...draft, status: "planned", version: 2 } });
    expect(draft.status).toBe("draft");
  });

  it("rejects illegal transitions without changing the trip", () => {
    expect(applyEvent(draft, "complete")).toEqual({
      ok: false,
      error: { kind: "invalid_transition", from: "draft", event: "complete" },
    });
  });

  it("final states are absorbing", () => {
    tripStatuses.filter(isFinal).forEach((status) => {
      expect(availableEvents(status)).toEqual([]);
      tripEvents.forEach((event) => {
        expect(nextStatus(status, event)).toBeUndefined();
      });
    });
  });

  it("version counts exactly the accepted events for any event sequence", () => {
    fc.assert(
      fc.property(fc.array(fc.constantFrom(...tripEvents), { maxLength: 30 }), (events) => {
        const accepted = events.reduce(
          (acc, event) => {
            const next = applyEvent(acc.trip, event);
            return next.ok ? { trip: next.value, count: acc.count + 1 } : acc;
          },
          { trip: draft, count: 0 },
        );
        return accepted.trip.version === draft.version + accepted.count && replay(events).status === accepted.trip.status;
      }),
    );
  });

  it("availableEvents is exactly the set of accepted events", () => {
    fc.assert(
      fc.property(fc.constantFrom(...tripStatuses), fc.constantFrom(...tripEvents), (status, event) =>
        availableEvents(status).includes(event) === applyEvent({ ...draft, status }, event).ok,
      ),
    );
  });
});
