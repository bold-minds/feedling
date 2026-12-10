import { expect } from "@playwright/test";
import { createBdd } from "playwright-bdd";
import { programAddress } from "../addresses.ts";

const { Given, When, Then } = createBdd();

Given("you have no feeds yet", async ({ request }) => {
  const res = await request.get(`${programAddress}/api/feeds`);
  expect(res.status()).toBe(200);
  expect(await res.json()).toEqual({ feeds: [], unread_total: 0 });
});

When("you open Feedling", async ({ page }) => {
  await page.goto("/");
});

Then(
  "the first screen says {string} and {string} with one Browse feeds button.",
  async ({ page }, welcome: string, line: string) => {
    await expect(page.getByText(welcome, { exact: true })).toBeVisible();
    await expect(page.getByText(line, { exact: true })).toBeVisible();
    await expect(
      page.getByRole("button", { name: "Browse feeds" }),
    ).toHaveCount(1);
  },
);
