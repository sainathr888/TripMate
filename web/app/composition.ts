import "server-only";
import { cookies } from "next/headers";
import { OpenFeature, TypedInMemoryProvider } from "@openfeature/server-sdk";
import { evaluateFlags, type Flags } from "../src/application/flags.gen";
import type { TripGateway } from "../src/application/trips";
import { parseTheme, type Theme } from "../src/domain/theme";
import { parseFlagOverrides, toInMemoryConfig } from "../src/infrastructure/flags";
import { makeHttpTripGateway } from "../src/infrastructure/httpTripGateway";

export const tripGateway = (): TripGateway =>
  makeHttpTripGateway(process.env["TRIPMATE_API_URL"] ?? "http://localhost:8080", fetch);

const flagsReady = parseFlagOverrides(process.env["TRIPMATE_FLAGS"]).then((parsed) =>
  parsed.ok
    ? OpenFeature.setProviderAndWait(new TypedInMemoryProvider(toInMemoryConfig(parsed.value)))
    : Promise.reject(new Error(`TRIPMATE_FLAGS: ${parsed.error}`)),
);

export const featureFlags = async (): Promise<Flags> => {
  await flagsReady;
  return evaluateFlags(OpenFeature.getClient());
};

export const themeCookie = "theme";

export const currentTheme = async (): Promise<Theme> => parseTheme((await cookies()).get(themeCookie)?.value);
