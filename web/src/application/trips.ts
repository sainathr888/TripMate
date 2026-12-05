import { err, type Result } from "../domain/result";
import { applyEvent, parseName, type DomainError, type Trip } from "../domain/trip/trip";
import type { TripEvent } from "../domain/trip/lifecycle.gen";

export type GatewayError =
  | { readonly kind: "not_found" }
  | { readonly kind: "version_conflict" }
  | { readonly kind: "rejected"; readonly code: string; readonly message: string }
  | { readonly kind: "unavailable"; readonly message: string };

export type AppError = DomainError | GatewayError;

export type TripGateway = {
  readonly list: () => Promise<Result<readonly Trip[], GatewayError>>;
  readonly create: (name: string) => Promise<Result<Trip, GatewayError>>;
  readonly transition: (
    id: string,
    event: TripEvent,
    expectedVersion: number,
  ) => Promise<Result<Trip, GatewayError>>;
};

export const listTrips = (gateway: TripGateway): Promise<Result<readonly Trip[], AppError>> =>
  gateway.list();

export const createTrip = async (
  gateway: TripGateway,
  rawName: string,
): Promise<Result<Trip, AppError>> => {
  const name = parseName(rawName);
  return name.ok ? gateway.create(name.value) : err(name.error);
};

export const transitionTrip = async (
  gateway: TripGateway,
  trip: Trip,
  event: TripEvent,
): Promise<Result<Trip, AppError>> => {
  const local = applyEvent(trip, event);
  return local.ok ? gateway.transition(trip.id, event, trip.version) : err(local.error);
};

export const describeError = (error: AppError): string => {
  switch (error.kind) {
    case "invalid_name":
      return `Trip name must be 1-120 characters (got ${String(error.length)}).`;
    case "invalid_transition":
      return `Cannot ${error.event} a ${error.from} trip.`;
    case "unknown_status":
      return `Unknown trip status "${error.raw}".`;
    case "unknown_event":
      return `Unknown trip event "${error.raw}".`;
    case "not_found":
      return "Trip no longer exists.";
    case "version_conflict":
      return "Trip was changed elsewhere. Reload and try again.";
    case "rejected":
      return `${error.code}: ${error.message}`;
    case "unavailable":
      return `Service unavailable: ${error.message}`;
  }
};

export const replaceTrip = (trips: readonly Trip[], updated: Trip): readonly Trip[] =>
  trips.map((trip) => (trip.id === updated.id ? updated : trip));
