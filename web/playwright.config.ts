import { defineConfig } from "@playwright/test";

// The behavior tests live in the repo's e2e/ folder; each one starts the installed feedling program itself,
// on throwaway data files, and drives a headless browser against it.
export default defineConfig({
  testDir: "../e2e",
  fullyParallel: true,
  reporter: "list",
  use: { headless: true },
});
