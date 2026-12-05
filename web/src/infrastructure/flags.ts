import { err, ok, type Result } from "../domain/result";
import { flagKeys, specFlagKeys, type FlagKey } from "../application/flags.gen";

export type FlagOverrides = Readonly<Partial<Record<FlagKey, boolean>>>;

type InMemoryFlag = {
  readonly variants: { readonly value: boolean };
  readonly defaultVariant: "value";
  readonly disabled: false;
};

const isFlagKey = (key: string): key is FlagKey => flagKeys.some((known) => known === key);

const isRecord = (value: unknown): value is Readonly<Record<string, unknown>> =>
  typeof value === "object" && value !== null && !Array.isArray(value);

const validate = (value: unknown): Result<FlagOverrides, string> => {
  if (!isRecord(value)) {
    return err("flag overrides must be a JSON object of flag key to boolean");
  }
  const unknownKey = Object.keys(value).find((key) => !specFlagKeys.includes(key));
  if (unknownKey !== undefined) {
    return err(`unknown flag "${unknownKey}"; declare it in specs/flags/flags.json`);
  }
  const notBoolean = Object.entries(value).find(([, v]) => typeof v !== "boolean");
  return notBoolean === undefined
    ? ok(Object.fromEntries(Object.entries(value).filter(([key]) => isFlagKey(key))))
    : err(`flag "${notBoolean[0]}" must be true or false`);
};

export const parseFlagOverrides = async (raw: string | undefined): Promise<Result<FlagOverrides, string>> =>
  raw === undefined || raw.trim() === ""
    ? ok({})
    : new Response(raw).json().then(validate, () => err("flag overrides are not valid JSON"));

export const toInMemoryConfig = (overrides: FlagOverrides): Readonly<Record<string, InMemoryFlag>> =>
  Object.fromEntries(
    Object.entries(overrides).map(([key, value]) => [
      key,
      { variants: { value }, defaultVariant: "value", disabled: false },
    ]),
  );
