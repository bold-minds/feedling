import { expect } from "@playwright/test";
import { createBdd } from "playwright-bdd";
import { startWith } from "../program.ts";

const { Given, When, Then } = createBdd();

Given(
  "the topics show Go programming 19 feeds, AI & agents 42 feeds and ten more",
  async ({ page }) => {
    await page.goto("/browse");
    await expect(page.getByRole("listitem")).toHaveCount(12);
    await expect(page.getByRole("listitem").first()).toHaveText(
      "Go programming 19 feeds",
    );
    await expect(page.getByRole("listitem").nth(1)).toHaveText(
      "AI & agents 42 feeds",
    );
  },
);

When("you tap Go programming", async ({ page }) => {
  await page.getByRole("link", { name: /^Go programming/ }).click();
});

Then(
  "it shows The Go Blog \\({string}\\), Go Weekly \\({string}\\) and Dave Cheney \\({string}\\) among its 19 feeds, each with Subscribe, and a description longer than the line wraps onto several lines instead of being cut off.",
  async ({ page }, blog: string, weekly: string, cheney: string) => {
    await expect(page.getByRole("listitem")).toHaveCount(19);
    // A description cut off would stay one line: at a phone's width (playwright.config.ts) the two long ones take more.
    const shown = [
      ["The Go Blog", blog, 0],
      ["Go Weekly", weekly, 2],
      ["Dave Cheney", cheney, 2],
    ] as const;
    for (const [name, about, severalLines] of shown) {
      const row = page
        .getByRole("listitem")
        .filter({ has: page.getByText(name, { exact: true }) });
      await expect(
        row.getByRole("button", { name: "Subscribe" }),
      ).toBeVisible();
      const description = row.getByText(about, { exact: true });
      await expect(description).toBeVisible();
      if (severalLines === 0) continue;
      const lines = await description.evaluate(
        (el) =>
          el.getBoundingClientRect().height /
          parseFloat(getComputedStyle(el).lineHeight),
      );
      expect(Math.round(lines)).toBeGreaterThanOrEqual(severalLines);
    }
  },
);

Given(
  "you already follow Dave Cheney, one of the 19 Go programming feeds",
  async () => {
    await startWith([
      { id: "dave-cheney", name: "Dave Cheney", topic: "go-programming" },
    ]);
  },
);

When("you open Go programming", async ({ page }) => {
  await page.goto("/browse/go-programming");
});

Then(
  'Dave Cheney shows "Subscribed" in place of Subscribe and The Go Blog and Go Weekly keep Subscribe.',
  async ({ page }) => {
    const row = (name: string) =>
      page
        .getByRole("listitem")
        .filter({ has: page.getByText(name, { exact: true }) });
    await expect(row("Dave Cheney").getByText("Subscribed")).toBeVisible();
    await expect(
      row("Dave Cheney").getByRole("button", { name: "Subscribe" }),
    ).toHaveCount(0);
    for (const name of ["The Go Blog", "Go Weekly"]) {
      await expect(
        row(name).getByRole("button", { name: "Subscribe" }),
      ).toBeVisible();
    }
  },
);
