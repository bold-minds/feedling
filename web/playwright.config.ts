import { defineConfig } from "@playwright/test";
import { defineBddConfig } from "playwright-bdd";
import {
  programPort as program,
  sitePort as site,
} from "./features/addresses.ts";

// Behavior tests: features/*.feature, each scenario's Given/When/Then as its story words it, their steps in
// features/steps/ (playwright-bdd). E2E tests: e2e/*.spec.ts. Both run headless on what webServer starts: the site,
// built and started as its own program, and, when the app has one, the program the site calls, each on a port of
// its own and the program on a throwaway data folder.
export default defineConfig({
  reporter: "list",
  workers: 1,
  use: { baseURL: `http://127.0.0.1:${site}`, headless: true },
  projects: [
    {
      name: "behavior",
      testDir: defineBddConfig({
        features: "features/*.feature",
        steps: "features/steps/*.ts",
      }),
    },
    { name: "e2e", testDir: "e2e" },
  ],
  webServer: [
    {
      command: `npx astro build && HOST=127.0.0.1 PORT=${site} node dist/server/entry.mjs`,
      url: `http://127.0.0.1:${site}`,
      timeout: 120_000,
    },
    // The Feedling program, built into a throwaway folder and run there, so its data files sit beside it.
    {
      command: `D="$(mktemp -d)" && go -C .. build -o "$D/feedling" ./cmd/feedling && cd "$D" && exec ./feedling -addr 127.0.0.1:${program}`,
      port: Number(program),
      timeout: 120_000,
    },
  ],
});
