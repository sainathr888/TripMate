import { err, ok, type Result } from "../result";
import {
  finalTripStatuses,
  tripEvents,
  tripStatuses,
  tripTransitions,
  type TripEvent,
  type TripStatus,
} from "./lifecycle.gen";

export type Trip = {
  readonly id: string;
  readonly name: string;
  readonly status: TripStatus;
  readonly version: number;
};

export type TripName = string & { readonly brand: "TripName" };

export type DomainError =
  | { readonly kind: "invalid_name"; readonly length: number }
  | { readonly kind: "invalid_transition"; readonly from: TripStatus; readonly event: TripEvent }
  | { readonly kind: "unknown_status"; readonly raw: string }
  | { readonly kind: "unknown_event"; readonly raw: string };

export const maxNameLength = 120;

export const parseName = (raw: string): Result<TripName, DomainError> => {
  const trimmed = raw.trim();
  const length = Array.from(trimmed).length;
  return length === 0 || length > maxNameLength
    ? err({ kind: "invalid_name", length })
    : ok(trimmed as TripName);
};

const isMember = <T extends string>(values: readonly T[], raw: string): raw is T =>
  values.some((value) => value === raw);

export const parseStatus = (raw: string): Result<TripStatus, DomainError> =>
  isMember(tripStatuses, raw) ? ok(raw) : err({ kind: "unknown_status", raw });

export const parseEvent = (raw: string): Result<TripEvent, DomainError> =>
  isMember(tripEvents, raw) ? ok(raw) : err({ kind: "unknown_event", raw });

export const isFinal = (status: TripStatus): boolean => finalTripStatuses.includes(status);

export const nextStatus = (from: TripStatus, event: TripEvent): TripStatus | undefined =>
  tripTransitions.find((t) => t.from === from && t.event === event)?.to;

export const availableEvents = (status: TripStatus): readonly TripEvent[] =>
  tripTransitions.filter((t) => t.from === status).map((t) => t.event);

export const applyEvent = (trip: Trip, event: TripEvent): Result<Trip, DomainError> => {
  const to = nextStatus(trip.status, event);
  return to === undefined
    ? err({ kind: "invalid_transition", from: trip.status, event })
    : ok({ ...trip, status: to, version: trip.version + 1 });
};
