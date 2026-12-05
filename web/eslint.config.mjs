import js from "@eslint/js";
import nextPlugin from "@next/eslint-plugin-next";
import functional from "eslint-plugin-functional";
import reactHooks from "eslint-plugin-react-hooks";
import tseslint from "typescript-eslint";

const noComments = {
  meta: {
    type: "problem",
    schema: [],
    messages: {
      comment:
        "Comments drift from code. Encode intent in names, types, tests or docs/adr instead.",
    },
  },
  create: (context) => ({
    Program: () => {
      context.sourceCode.getAllComments().forEach((comment) => {
        context.report({ loc: comment.loc, messageId: "comment" });
      });
    },
  }),
};

const sideEffectGlobals = [
  { name: "setTimeout", message: "Timers hide time-dependent behaviour. Model time as explicit state or input." },
  { name: "setInterval", message: "Timers hide time-dependent behaviour. Model time as explicit state or input." },
  { name: "requestAnimationFrame", message: "Use CSS transitions or an explicit state machine." },
  { name: "localStorage", message: "Browser storage is a side effect; add an infrastructure port." },
  { name: "sessionStorage", message: "Browser storage is a side effect; add an infrastructure port." },
  { name: "fetch", message: "Network I/O lives behind an application port; inject fetch from app/ (composition root)." },
];

const sideEffectProperties = [
  { object: "Date", property: "now", message: "Time is a side effect; pass the current time in as a parameter." },
  { object: "Math", property: "random", message: "Randomness is a side effect; inject a random source." },
  { object: "process", property: "env", message: "Read configuration only in app/composition.ts and pass values explicitly." },
  { object: "console", message: "Return values or typed errors instead of logging from library code." },
  { object: "window", property: "location", message: "Use next/navigation from app/ instead." },
];

const palette =
  "slate|gray|zinc|neutral|stone|red|orange|amber|yellow|lime|green|emerald|teal|cyan|sky|blue|indigo|violet|purple|fuchsia|pink|rose|black|white";

const stylingRules = [
  { selector: "JSXAttribute[name.name='style']", message: "Style with Tailwind classes backed by theme tokens in app/globals.css, not inline styles." },
  {
    selector: "JSXAttribute[name.name='className'] Literal[value=/\\[(#|rgb|hsl|oklch)/]",
    message: "Arbitrary colours bypass the theme. Add a token to @theme in app/globals.css.",
  },
  {
    selector: `JSXAttribute[name.name='className'] Literal[value=/(^|\\s|:)(bg|text|border|ring|fill|stroke|outline|divide|from|to|via|shadow|accent|caret|decoration)-(${palette})(-\\d+)?(\\/\\d+)?(\\s|$)/]`,
    message: "Raw palette colours bypass the theme. Use semantic tokens (surface, panel, ink, muted, line, accent, danger).",
  },
];

export default tseslint.config(
  {
    ignores: [".next/**", "coverage/**", "node_modules/**", "next-env.d.ts", "**/*.gen.ts", "eslint.config.mjs", "postcss.config.mjs", ".dependency-cruiser.cjs"],
  },
  { linterOptions: { noInlineConfig: true, reportUnusedDisableDirectives: "error" } },
  js.configs.recommended,
  ...tseslint.configs.strictTypeChecked,
  ...tseslint.configs.stylisticTypeChecked,
  {
    languageOptions: { parserOptions: { projectService: true, tsconfigRootDir: import.meta.dirname } },
    plugins: {
      functional,
      "react-hooks": reactHooks,
      "@next/next": nextPlugin,
      local: { rules: { "no-comments": noComments } },
    },
    rules: {
      ...nextPlugin.configs.recommended.rules,
      ...nextPlugin.configs["core-web-vitals"].rules,
      "react-hooks/rules-of-hooks": "error",
      "react-hooks/exhaustive-deps": "error",
      "local/no-comments": "error",
      "functional/no-let": "error",
      "functional/no-classes": "error",
      "functional/no-this-expressions": "error",
      "functional/no-loop-statements": "error",
      "functional/no-throw-statements": "error",
      "functional/no-try-statements": "error",
      "functional/immutable-data": ["error", { ignoreImmediateMutation: true }],
      "functional/prefer-property-signatures": "error",
      "@typescript-eslint/consistent-type-definitions": ["error", "type"],
      "@typescript-eslint/switch-exhaustiveness-check": [
        "error",
        { allowDefaultCaseForExhaustiveSwitch: false, requireDefaultForNonUnion: true },
      ],
      "@typescript-eslint/strict-boolean-expressions": "error",
      "@typescript-eslint/no-explicit-any": "error",
      "@typescript-eslint/no-non-null-assertion": "error",
      "@typescript-eslint/ban-ts-comment": ["error", { "ts-expect-error": true, "ts-ignore": true, "ts-nocheck": true }],
      "no-restricted-globals": ["error", ...sideEffectGlobals],
      "no-restricted-properties": ["error", ...sideEffectProperties],
      "no-restricted-imports": [
        "error",
        {
          paths: [
            {
              name: "react",
              importNames: ["useEffect", "useLayoutEffect", "useInsertionEffect", "Component", "PureComponent"],
              message:
                "Effects and class components hide data flow. Derive state during render, handle events in handlers, or fetch in server components.",
            },
          ],
          patterns: [{ group: ["lodash", "lodash/*", "moment"], message: "Use the standard library (Array, Intl, Temporal)." }],
        },
      ],
      "no-restricted-syntax": [
        "error",
        { selector: "TSEnumDeclaration", message: "Use an `as const` array and a derived union type instead of enum." },
        { selector: "ExportDefaultDeclaration", message: "Use named exports so symbols have one name everywhere." },
        { selector: "NewExpression[callee.name='Date']", message: "Time is a side effect; pass the current time in." },
        { selector: "SwitchCase[test=null]", message: "default cases defeat exhaustiveness checking; list every case." },
        { selector: "TSAsExpression > TSUnknownKeyword", message: "Double casts bypass the type system; parse the value instead." },
        ...stylingRules,
      ],
    },
  },
  {
    files: ["app/**", "next.config.ts", "vitest.config.ts"],
    rules: {
      "no-restricted-syntax": ["error", ...stylingRules],
      "no-restricted-globals": "off",
      "no-restricted-properties": "off",
    },
  },
  {
    files: ["src/**/*.test.ts", "src/**/*.test.tsx", "test/**"],
    rules: {
      "functional/immutable-data": "off",
      "@typescript-eslint/unbound-method": "off",
    },
  },
);
