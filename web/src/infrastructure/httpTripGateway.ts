import createClient from "openapi-fetch";
import { err, ok, type Result } from "../domain/result";
import type { Trip } from "../domain/trip/trip";
import type { GatewayError, TripGateway } from "../application/trips";
import type { components, paths } from "./api.gen";

type TripDto = components["schemas"]["Trip"];
type ProblemDto = components["schemas"]["Problem"];

type Outcome<T> = {
  readonly data?: T;
  readonly error?: unknown;
  readonly response: Response;
};

const toTrip = (dto: TripDto): Trip => ({
  id: dto.id,
  name: dto.name,
  status: dto.status,
  version: dto.version,
});

const isProblem = (body: unknown): body is ProblemDto =>
  typeof body === "object" &&
  body !== null &&
  "code" in body &&
  "message" in body &&
  typeof body.code === "string" &&
  typeof body.message === "string";

const toGatewayError = (status: number, body: unknown): GatewayError => {
  if (status === 404) {
    return { kind: "not_found" };
  }
  if (status === 409) {
    return { kind: "version_conflict" };
  }
  return isProblem(body)
    ? { kind: "rejected", code: body.code, message: body.message }
    : { kind: "unavailable", message: `HTTP ${String(status)}` };
};

const settle = <T, U>(
  call: Promise<Outcome<T>>,
  map: (data: T) => U,
): Promise<Result<U, GatewayError>> =>
  call.then(
    (outcome) =>
      outcome.data === undefined
        ? err(toGatewayError(outcome.response.status, outcome.error))
        : ok(map(outcome.data)),
    (reason: unknown) => err({ kind: "unavailable", message: String(reason) }),
  );

export const makeHttpTripGateway = (baseUrl: string, fetchImpl: typeof fetch): TripGateway => {
  const client = createClient<paths>({ baseUrl, fetch: fetchImpl });
  return {
    list: () => settle(client.GET("/trips"), (data) => data.items.map(toTrip)),
    create: (name) => settle(client.POST("/trips", { body: { name } }), toTrip),
    transition: (id, event, expectedVersion) =>
      settle(
        client.POST("/trips/{tripId}/transitions", {
          params: { path: { tripId: id } },
          body: { event, expectedVersion },
        }),
        toTrip,
      ),
  };
};
