// @vitest-environment node
import svelte from "@astrojs/svelte/server.js";
import { experimental_AstroContainer as AstroContainer } from "astro/container";
import { expect, test } from "vitest";
import Index from "../../src/pages/index.astro";
import CatchAll from "../../src/pages/[...path].astro";

test("an address the site doesn't know shows All items, as the site's own address does", async () => {
  const container = await AstroContainer.create();
  container.addServerRenderer({ name: "@astrojs/svelte", renderer: svelte });
  expect(await container.renderToString(CatchAll)).toBe(
    await container.renderToString(Index),
  );
});
