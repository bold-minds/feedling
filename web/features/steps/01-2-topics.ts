import { expect } from "@playwright/test";
import { createBdd } from "playwright-bdd";

const { Given, When, Then } = createBdd();

Given("the first screen shows Browse feeds", async ({ page }) => {
  await page.goto("/");
  await expect(
    page.getByRole("button", { name: "Browse feeds" }),
  ).toBeVisible();
});

When("you tap Browse feeds", async ({ page }) => {
  await page.getByRole("button", { name: "Browse feeds" }).click();
});

Then(
  "the topics show: Go programming 19 feeds, AI & agents 42 feeds, Software architecture 50 feeds, Startups & SaaS 40 feeds, Web performance & front-end 44 feeds, Homelab & self-hosting 26 feeds, Personal finance 43 feeds, Motorcycles 33 feeds, Drums & music 29 feeds, Mind & mental health 34 feeds, Fitness 26 feeds and Retro gaming & VR 32 feeds.",
  async ({ page }) => {
    await expect(page.getByRole("listitem")).toHaveText([
      "Go programming 19 feeds",
      "AI & agents 42 feeds",
      "Software architecture 50 feeds",
      "Startups & SaaS 40 feeds",
      "Web performance & front-end 44 feeds",
      "Homelab & self-hosting 26 feeds",
      "Personal finance 43 feeds",
      "Motorcycles 33 feeds",
      "Drums & music 29 feeds",
      "Mind & mental health 34 feeds",
      "Fitness 26 feeds",
      "Retro gaming & VR 32 feeds",
    ]);
  },
);
