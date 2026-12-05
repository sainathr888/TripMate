import { describeError, listTrips } from "../src/application/trips";
import { TripBoard } from "../src/ui/TripBoard";
import { createTripAction, transitionTripAction } from "./actions";
import { tripGateway } from "./composition";

export const dynamic = "force-dynamic";

export default async function HomePage() {
  const trips = await listTrips(tripGateway());
  return trips.ok ? (
    <TripBoard
      initialTrips={trips.value}
      actions={{ create: createTripAction, transition: transitionTripAction }}
    />
  ) : (
    <p role="alert" className="mx-auto max-w-3xl px-6 py-8 text-danger">
      {describeError(trips.error)}
    </p>
  );
}
