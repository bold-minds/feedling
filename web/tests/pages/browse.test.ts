// @vitest-environment node
import { within } from "@testing-library/dom";
import svelte from "@astrojs/svelte/server.js";
import { experimental_AstroContainer as AstroContainer } from "astro/container";
import { JSDOM } from "jsdom";
import { expect, test } from "vitest";
import Browse from "../../src/pages/browse.astro";

test("the Browse feeds address shows Browse feeds under the Feedling logo line", async () => {
  const container = await AstroContainer.create();
  container.addServerRenderer({ name: "@astrojs/svelte", renderer: svelte });
  const { document } = new JSDOM(await container.renderToString(Browse)).window;
  expect(document.title).toBe("Feedling: Browse feeds");
  const body = within(document.body);
  expect(body.getByRole("banner").textContent).toBe("Feedling");
  expect(body.getByRole("heading", { name: "Browse feeds" })).toBeTruthy();
});
