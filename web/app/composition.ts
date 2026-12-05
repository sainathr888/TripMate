import "server-only";
import type { TripGateway } from "../src/application/trips";
import { makeHttpTripGateway } from "../src/infrastructure/httpTripGateway";

export const tripGateway = (): TripGateway =>
  makeHttpTripGateway(process.env["TRIPMATE_API_URL"] ?? "http://localhost:8080", fetch);
