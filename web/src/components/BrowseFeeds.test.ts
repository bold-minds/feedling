import { fireEvent, render, screen } from "@testing-library/svelte";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { topics, topicsFailed } from "../lib/state.ts";
import BrowseFeeds from "./BrowseFeeds.svelte";

beforeEach(() => {
  topics.set(null);
  topicsFailed.set(false);
});
afterEach(() => vi.unstubAllGlobals());

function answer(body: unknown) {
  vi.stubGlobal("fetch", () => Promise.resolve(Response.json(body)));
}

const feed = (id: string) => ({ id, name: id, about: "", subscribed: false });

test("each topic shows with the number of feeds it has", async () => {
  answer({
    topics: [
      {
        id: "go-programming",
        name: "Go programming",
        feeds: [feed("a"), feed("b")],
      },
      {
        id: "ai-and-agents",
        name: "AI & agents",
        feeds: [feed("c"), feed("d"), feed("e")],
      },
    ],
  });

  const { container } = render(BrowseFeeds);

  await screen.findByText("Go programming");
  expect(container).toMatchSnapshot();
  expect(screen.getByRole("heading", { name: "Browse feeds" })).toBeTruthy();
  expect(
    screen.getAllByRole("listitem").map((item) => item.textContent.trim()),
  ).toEqual(["Go programming 2 feeds", "AI & agents 3 feeds"]);
});

test("a topic with one feed says 1 feed", async () => {
  answer({ topics: [{ id: "x", name: "Fitness", feeds: [feed("a")] }] });

  render(BrowseFeeds);

  await screen.findByText("1 feed");
});

test("when Feedling can't be reached, the screen says so and Try again asks again", async () => {
  vi.stubGlobal("fetch", () => Promise.reject(new TypeError("fetch failed")));
  render(BrowseFeeds);
  await screen.findByText("Feedling can't be reached.");

  answer({ topics: [{ id: "x", name: "Fitness", feeds: [feed("a")] }] });
  await fireEvent.click(screen.getByRole("button", { name: "Try again" }));

  await screen.findByText("Fitness");
  expect(screen.queryByText("Feedling can't be reached.")).toBeNull();
});

test("each topic is a link to its own address", async () => {
  answer({
    topics: [
      { id: "go-programming", name: "Go programming", feeds: [feed("a")] },
      { id: "ai-and-agents", name: "AI & agents", feeds: [feed("c")] },
    ],
  });

  render(BrowseFeeds);

  const link = await screen.findByRole("link", { name: /^Go programming/ });
  expect(link.getAttribute("href")).toBe("/browse/go-programming");
  expect(
    screen.getByRole("link", { name: /^AI & agents/ }).getAttribute("href"),
  ).toBe("/browse/ai-and-agents");
});
