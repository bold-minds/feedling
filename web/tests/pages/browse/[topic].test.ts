// @vitest-environment node
import { within } from "@testing-library/dom";
import svelte from "@astrojs/svelte/server.js";
import { experimental_AstroContainer as AstroContainer } from "astro/container";
import { JSDOM } from "jsdom";
import { expect, test } from "vitest";
import Topic from "../../../src/pages/browse/[topic].astro";

test("a topic's address shows the topic screen under the Feedling logo line", async () => {
  const container = await AstroContainer.create();
  container.addServerRenderer({ name: "@astrojs/svelte", renderer: svelte });
  // With a client renderer the island carries its props, which is where the address's topic id shows.
  container.addClientRenderer({
    name: "@astrojs/svelte",
    entrypoint: "@astrojs/svelte/client.js",
  });
  const html = await container.renderToString(Topic, {
    params: { topic: "go-programming" },
  });
  const { document } = new JSDOM(html).window;
  expect(document.title).toBe("Feedling: Topic");
  expect(within(document.body).getByRole("banner").textContent).toBe(
    "Feedling",
  );
  // The topic's screen is the island the page makes, given the address's topic id (Astro serializes a prop as [0, value]).
  const island = document.querySelector("astro-island");
  expect(island?.getAttribute("component-url")).toContain("TopicFeeds.svelte");
  expect(JSON.parse(island?.getAttribute("props") ?? "{}")).toEqual({
    id: [0, "go-programming"],
  });
});
