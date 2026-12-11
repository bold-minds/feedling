import { defineConfig } from "@playwright/test";
import { defineBddConfig } from "playwright-bdd";

// Behavior tests: features/*.feature, each scenario's Given/When/Then as its story words it, their steps in
// features/steps/ (playwright-bdd). E2E tests: e2e/*.spec.ts. Both run headless against the app's programs, which
// Docker Compose starts from compose.yaml (`task behavior` and `task e2e` bring it up and down): the config starts
// nothing. The site is at SITE_URL, by default the port compose.yaml publishes it on. Before each scenario and each
// e2e test, restart the program on empty data: `docker compose restart --timeout 1 <program>` then
// `docker compose up --wait --no-build --no-recreate <program>`, in a `Before` hook (steps) and a `beforeEach` (e2e).
const site = process.env.SITE_PORT ?? "4321";

export default defineConfig({
  reporter: "list",
  workers: 1,
  use: {
    baseURL: process.env.SITE_URL ?? `http://127.0.0.1:${site}`,
    headless: true,
  },
  projects: [
    {
      name: "behavior",
      // Feedling is a phone-first app, and the stories name no width: its scenarios run at a phone's.
      use: { viewport: { width: 390, height: 844 } },
      testDir: defineBddConfig({
        features: "features/*.feature",
        steps: "features/steps/*.ts",
      }),
    },
    { name: "e2e", testDir: "e2e" },
  ],
});
