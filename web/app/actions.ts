"use server";

import type { Result } from "../src/domain/result";
import type { TripEvent } from "../src/domain/trip/lifecycle.gen";
import type { Trip } from "../src/domain/trip/trip";
import { createTrip, transitionTrip, type AppError } from "../src/application/trips";
import { cookies } from "next/headers";
import { parseTheme, type Theme } from "../src/domain/theme";
import { themeCookie, tripGateway } from "./composition";

export async function createTripAction(name: string): Promise<Result<Trip, AppError>> {
  return createTrip(tripGateway(), name);
}

export async function transitionTripAction(
  trip: Trip,
  event: TripEvent,
): Promise<Result<Trip, AppError>> {
  return transitionTrip(tripGateway(), trip, event);
}

export async function setThemeAction(theme: Theme): Promise<void> {
  (await cookies()).set(themeCookie, parseTheme(theme), { path: "/", sameSite: "lax", httpOnly: true });
}
