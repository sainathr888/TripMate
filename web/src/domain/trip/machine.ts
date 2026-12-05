import { createMachine } from "xstate";
import { initialTripStatus, tripStatuses, tripTransitions } from "./lifecycle.gen";
import { isFinal } from "./trip";

const stateNode = (status: (typeof tripStatuses)[number]) =>
  isFinal(status)
    ? { type: "final" as const }
    : {
        on: Object.fromEntries(
          tripTransitions.filter((t) => t.from === status).map((t) => [t.event, { target: t.to }]),
        ),
      };

export const tripMachine = createMachine({
  id: "tripLifecycle",
  initial: initialTripStatus,
  states: Object.fromEntries(tripStatuses.map((status) => [status, stateNode(status)])),
});
