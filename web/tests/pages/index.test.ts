// @vitest-environment node
import { within } from "@testing-library/dom";
import svelte from "@astrojs/svelte/server.js";
import { experimental_AstroContainer as AstroContainer } from "astro/container";
import { JSDOM } from "jsdom";
import { expect, test } from "vitest";
import Index from "../../src/pages/index.astro";

test("the site's address opens All items under the Feedling logo line", async () => {
  const container = await AstroContainer.create();
  container.addServerRenderer({ name: "@astrojs/svelte", renderer: svelte });
  const html = await container.renderToString(Index);
  const { document } = new JSDOM(html).window;
  expect(document.title).toBe("Feedling: All items");
  const body = within(document.body);
  expect(body.getByRole("banner").textContent).toBe("Feedling");
  const heading = body.getByRole("heading", { name: "All items" });
  // The page's own markup, without the island's wrapper, which names the folder the site is built in.
  expect(heading.outerHTML).toMatchSnapshot();
});
