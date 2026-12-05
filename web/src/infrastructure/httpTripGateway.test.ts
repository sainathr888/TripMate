import { describe, expect, it } from "vitest";
import { makeHttpTripGateway } from "./httpTripGateway";

const tripDto = { id: "t1", name: "Goa", status: "draft", version: 1, availableEvents: ["plan", "cancel"] };
const trip = { id: "t1", name: "Goa", status: "draft", version: 1 };

const json = (status: number, body: unknown): Response =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

const recording = (response: Response) => {
  const calls: Request[] = [];
  const fetchImpl: typeof fetch = (input) => {
    calls.push(new Request(input));
    return Promise.resolve(response);
  };
  return { calls, gateway: makeHttpTripGateway("http://api.test", fetchImpl) };
};

describe("http trip gateway", () => {
  it("lists trips as domain values", async () => {
    const { gateway, calls } = recording(json(200, { items: [tripDto] }));
    expect(await gateway.list()).toEqual({ ok: true, value: [trip] });
    expect(calls[0]?.url).toBe("http://api.test/trips");
  });

  it("creates trips", async () => {
    const { gateway, calls } = recording(json(201, tripDto));
    expect(await gateway.create("Goa")).toEqual({ ok: true, value: trip });
    expect(await calls[0]?.json()).toEqual({ name: "Goa" });
  });

  it("posts transitions with the expected version", async () => {
    const { gateway, calls } = recording(json(200, { ...tripDto, status: "planned", version: 2 }));
    expect(await gateway.transition("t1", "plan", 1)).toEqual({
      ok: true,
      value: { ...trip, status: "planned", version: 2 },
    });
    expect(calls[0]?.url).toBe("http://api.test/trips/t1/transitions");
    expect(await calls[0]?.json()).toEqual({ event: "plan", expectedVersion: 1 });
  });

  it("maps 404 and 409 to typed errors", async () => {
    expect(await recording(json(404, { code: "not_found", message: "x" })).gateway.transition("t1", "plan", 1)).toEqual({
      ok: false,
      error: { kind: "not_found" },
    });
    expect(
      await recording(json(409, { code: "version_conflict", message: "x" })).gateway.transition("t1", "plan", 1),
    ).toEqual({ ok: false, error: { kind: "version_conflict" } });
  });

  it("maps other problems to rejected and bodiless failures to unavailable", async () => {
    expect(await recording(json(400, { code: "invalid_name", message: "bad" })).gateway.create("")).toEqual({
      ok: false,
      error: { kind: "rejected", code: "invalid_name", message: "bad" },
    });
    expect(await recording(json(500, { code: 1 })).gateway.list()).toEqual({
      ok: false,
      error: { kind: "unavailable", message: "HTTP 500" },
    });
    expect(await recording(new Response(null, { status: 503 })).gateway.list()).toEqual({
      ok: false,
      error: { kind: "unavailable", message: "HTTP 503" },
    });
  });

  it("maps network failures to unavailable", async () => {
    const gateway = makeHttpTripGateway("http://api.test", () => Promise.reject(new Error("offline")));
    expect(await gateway.list()).toEqual({ ok: false, error: { kind: "unavailable", message: "Error: offline" } });
  });
});
