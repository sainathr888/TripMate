"use client";

import { useState, useTransition, type SyntheticEvent } from "react";
import type { Result } from "../domain/result";
import type { TripEvent } from "../domain/trip/lifecycle.gen";
import { availableEvents, type Trip } from "../domain/trip/trip";
import { describeError, replaceTrip, type AppError } from "../application/trips";

export type TripBoardActions = {
  readonly create: (name: string) => Promise<Result<Trip, AppError>>;
  readonly transition: (trip: Trip, event: TripEvent) => Promise<Result<Trip, AppError>>;
};

type TripBoardProps = {
  readonly initialTrips: readonly Trip[];
  readonly actions: TripBoardActions;
};

export function TripBoard({ initialTrips, actions }: TripBoardProps) {
  const [trips, setTrips] = useState(initialTrips);
  const [name, setName] = useState("");
  const [problem, setProblem] = useState<string | undefined>(undefined);
  const [pending, startTransition] = useTransition();

  const settle = (result: Result<Trip, AppError>, merge: (trip: Trip) => void) => {
    if (result.ok) {
      merge(result.value);
      setProblem(undefined);
    } else {
      setProblem(describeError(result.error));
    }
  };

  const onCreate = (event: SyntheticEvent<HTMLFormElement>) => {
    event.preventDefault();
    startTransition(async () => {
      settle(await actions.create(name), (trip) => {
        setTrips((current) => [...current, trip]);
        setName("");
      });
    });
  };

  const onTransition = (trip: Trip, tripEvent: TripEvent) => {
    startTransition(async () => {
      settle(await actions.transition(trip, tripEvent), (updated) => {
        setTrips((current) => replaceTrip(current, updated));
      });
    });
  };

  return (
    <main className="mx-auto max-w-3xl space-y-6 px-6 py-8">
      <h1 className="text-3xl font-bold tracking-tight">Trips</h1>
      <form
        onSubmit={onCreate}
        aria-label="Create trip"
        className="flex flex-wrap items-end gap-3 rounded-card border border-line bg-panel p-4"
      >
        <label htmlFor="trip-name" className="sr-only">
          Trip name
        </label>
        <input
          placeholder="Trip name"
          className="min-w-48 flex-1 rounded-card border border-line bg-surface px-3 py-2 text-ink placeholder:text-muted focus:outline-2 focus:outline-accent"
          id="trip-name"
          name="name"
          value={name}
          onChange={(change) => {
            setName(change.currentTarget.value);
          }}
        />
        <button
          type="submit"
          disabled={pending}
          className="rounded-card bg-accent px-4 py-2 font-medium text-on-accent disabled:opacity-50"
        >
          Create
        </button>
      </form>
      {problem === undefined ? null : (
        <p role="alert" className="rounded-card border border-danger px-4 py-2 text-danger">
          {problem}
        </p>
      )}
      <ul aria-label="Trips" className="space-y-2">
        {trips.map((trip) => (
          <li
            key={trip.id}
            aria-label={trip.name}
            className="flex flex-wrap items-center gap-3 rounded-card border border-line bg-panel px-4 py-3"
          >
            <span className="flex-1 font-medium">{trip.name}</span>{" "}
            <span data-testid="status" className="rounded-full border border-line px-2 py-0.5 text-xs text-muted">
              {trip.status}
            </span>
            {availableEvents(trip.status).map((tripEvent) => (
              <button
                key={tripEvent}
                type="button"
                disabled={pending}
                className="rounded-card border border-line px-3 py-1 text-sm hover:border-accent hover:text-accent disabled:opacity-50"
                onClick={() => {
                  onTransition(trip, tripEvent);
                }}
              >
                {tripEvent}
              </button>
            ))}
          </li>
        ))}
      </ul>
    </main>
  );
}
