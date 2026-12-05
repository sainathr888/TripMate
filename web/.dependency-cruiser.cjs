const layer = (name) => `^src/${name}/`;
const pkg = (names) => `(^|/)node_modules/(${names})/`;

module.exports = {
  forbidden: [
    {
      name: "no-circular",
      severity: "error",
      comment: "Cycles make layers meaningless.",
      from: {},
      to: { circular: true },
    },
    {
      name: "domain-is-pure",
      severity: "error",
      comment: "src/domain may import only src/domain and pure libraries (xstate).",
      from: { path: layer("domain") },
      to: { pathNot: [layer("domain"), pkg("xstate|@xstate/graph|fast-check|vitest")] },
    },
    {
      name: "application-depends-only-on-domain",
      severity: "error",
      comment: "src/application declares ports; it must not know about infrastructure, UI or frameworks.",
      from: { path: layer("application") },
      to: { pathNot: [layer("application"), layer("domain"), pkg("vitest")] },
    },
    {
      name: "infrastructure-not-ui",
      severity: "error",
      comment: "Adapters implement application ports; they never render UI.",
      from: { path: layer("infrastructure") },
      to: { path: [layer("ui"), "^app/", pkg("react|react-dom|next")] },
    },
    {
      name: "ui-not-infrastructure",
      severity: "error",
      comment: "UI receives behaviour via props; only app/ wires infrastructure in.",
      from: { path: layer("ui") },
      to: { path: [layer("infrastructure"), "^app/", pkg("next")] },
    },
    {
      name: "src-not-app",
      severity: "error",
      comment: "app/ is the composition root; nothing in src/ may depend on it.",
      from: { path: "^src/" },
      to: { path: "^app/" },
    },
    {
      name: "no-unresolvable",
      severity: "error",
      from: {},
      to: { couldNotResolve: true },
    },
  ],
  options: {
    doNotFollow: { path: "node_modules" },
    exclude: { path: "\\.next|coverage" },
    tsPreCompilationDeps: true,
    tsConfig: { fileName: "tsconfig.json" },
    enhancedResolveOptions: { exportsFields: ["exports"], conditionNames: ["import", "require", "node", "default", "types"], extensions: [".ts", ".tsx", ".js", ".mjs", ".cjs", ".d.ts"] },
  },
};
