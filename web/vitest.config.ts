import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [react()],
  test: {
    globals: true,
    environment: "jsdom",
    setupFiles: ["./test/setup.ts"],
    include: ["src/**/*.test.{ts,tsx}"],
    coverage: {
      provider: "v8",
      include: ["src/**/*.{ts,tsx}"],
      exclude: ["src/**/*.gen.ts", "src/**/*.test.{ts,tsx}"],
      reporter: ["text", "cobertura", "lcov"],
      thresholds: {
        lines: 95,
        branches: 95,
        functions: 95,
        statements: 95,
        "src/domain/**": { lines: 100, branches: 100, functions: 100, statements: 100 },
        "src/application/**": { lines: 100, branches: 100, functions: 100, statements: 100 },
      },
    },
  },
});
