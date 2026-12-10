// @vitest-environment node
import { within } from "@testing-library/dom";
import { experimental_AstroContainer as AstroContainer } from "astro/container";
import { JSDOM } from "jsdom";
import { expect, test } from "vitest";
import Index from "../../src/pages/index.astro";

test("the site's address opens a page showing Feedling", async () => {
  const container = await AstroContainer.create();
  const html = await container.renderToString(Index);
  expect(html).toMatchSnapshot();
  const { document } = new JSDOM(html).window;
  expect(document.title).toBe("Feedling: Welcome");
  expect(within(document.body).getByRole("banner").textContent).toBe(
    "Feedling",
  );
});
