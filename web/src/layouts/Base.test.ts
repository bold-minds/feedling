// @vitest-environment node
import { within } from "@testing-library/dom";
import { experimental_AstroContainer as AstroContainer } from "astro/container";
import { JSDOM } from "jsdom";
import { expect, test } from "vitest";
import Base from "./Base.astro";

test("the layout titles the page and shows Feedling on the logo line above the page", async () => {
  const container = await AstroContainer.create();
  const html = await container.renderToString(Base, {
    props: { title: "All items" },
    slots: { default: "<h1>All items</h1>" },
  });
  expect(html).toMatchSnapshot();
  const { document } = new JSDOM(html).window;
  expect(document.title).toBe("Feedling: All items");
  const body = within(document.body);
  expect(body.getByRole("banner").textContent).toBe("Feedling");
  expect(body.getByRole("heading", { name: "All items" })).toBeTruthy();
});
