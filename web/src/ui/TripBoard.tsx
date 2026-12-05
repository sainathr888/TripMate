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
    <main>
      <h1>TripMate</h1>
      <form onSubmit={onCreate} aria-label="Create trip">
        <label htmlFor="trip-name">Trip name</label>
        <input
          id="trip-name"
          name="name"
          value={name}
          onChange={(change) => {
            setName(change.currentTarget.value);
          }}
        />
        <button type="submit" disabled={pending}>
          Create
        </button>
      </form>
      {problem === undefined ? null : <p role="alert">{problem}</p>}
      <ul aria-label="Trips">
        {trips.map((trip) => (
          <li key={trip.id} aria-label={trip.name}>
            <span>{trip.name}</span> <span data-testid="status">{trip.status}</span>
            {availableEvents(trip.status).map((tripEvent) => (
              <button
                key={tripEvent}
                type="button"
                disabled={pending}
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
