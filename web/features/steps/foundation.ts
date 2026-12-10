import { expect } from "@playwright/test";
import { createBdd } from "playwright-bdd";
import { programAddress } from "../addresses.ts";

const { Given, When, Then } = createBdd();

Given(
  "the Feedling program answers at its own address",
  async ({ request }) => {
    await request.get(programAddress);
  },
);

When("I open the Feedling site at its address", async ({ page }) => {
  await page.goto("/");
});

Then("I see Feedling", async ({ page }) => {
  await expect(page.getByRole("banner")).toHaveText("Feedling");
});
