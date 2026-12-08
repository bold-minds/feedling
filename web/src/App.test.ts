import { mount, unmount } from "svelte";
import { afterEach, expect, test } from "vitest";
import App from "./App.svelte";

let app: ReturnType<typeof mount> | undefined;

afterEach(() => {
  if (app) void unmount(app);
  app = undefined;
  document.body.innerHTML = "";
});

test("the page shows Feedling as its one heading", () => {
  app = mount(App, { target: document.body });

  const heading = document.querySelector("h1");
  expect(heading?.textContent).toBe("Feedling");
  expect(document.querySelectorAll("h1")).toHaveLength(1);
});
