import { fireEvent, render, screen, within } from "@testing-library/svelte";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { topics, topicsFailed } from "../lib/state.ts";
import TopicFeeds from "./TopicFeeds.svelte";

beforeEach(() => {
  topics.set(null);
  topicsFailed.set(false);
});
afterEach(() => vi.unstubAllGlobals());

function answer(body: unknown) {
  vi.stubGlobal("fetch", () => Promise.resolve(Response.json(body)));
}

const go = {
  id: "go-programming",
  name: "Go programming",
  feeds: [
    {
      id: "the-go-blog",
      name: "The Go Blog",
      about: "Official Go team blog",
      subscribed: false,
    },
    {
      id: "dave-cheney",
      name: "Dave Cheney",
      about:
        "Long-running Go writer; clear essays on error handling, API design and the language's habits",
      subscribed: true,
    },
  ],
};

test("a topic shows its name and each of its feeds with its one line", async () => {
  answer({ topics: [{ id: "other", name: "Other", feeds: [] }, go] });

  const { container } = render(TopicFeeds, { id: "go-programming" });

  await screen.findByRole("heading", { name: "Go programming" });
  expect(container).toMatchSnapshot();
  const rows = screen.getAllByRole("listitem");
  expect(rows).toHaveLength(2);
  const first = within(rows[0] as HTMLElement);
  expect(first.getByText("The Go Blog")).toBeTruthy();
  expect(first.getByText("Official Go team blog")).toBeTruthy();
});

test("a feed you don't have shows Subscribe and one you have shows Subscribed in its place", async () => {
  answer({ topics: [go] });

  render(TopicFeeds, { id: "go-programming" });

  const [blog, cheney] = (await screen.findAllByRole("listitem")) as [
    HTMLElement,
    HTMLElement,
  ];
  // The button names its feed, so a screen reader can tell nineteen Subscribe buttons apart.
  expect(
    within(blog).getByRole("button", { name: "Subscribe to The Go Blog" }),
  ).toBeTruthy();
  expect(within(blog).queryByText("Subscribed")).toBeNull();
  expect(within(cheney).getByText("Subscribed")).toBeTruthy();
  expect(within(cheney).queryByRole("button")).toBeNull();
});

test("a topic Feedling doesn't have shows All items, as every address it doesn't have does", async () => {
  vi.stubGlobal("fetch", (url: string) =>
    Promise.resolve(
      Response.json(
        url.endsWith("/api/topics")
          ? { topics: [go] }
          : { feeds: [], unread_total: 0 },
      ),
    ),
  );

  render(TopicFeeds, { id: "no-such-topic" });

  await screen.findByRole("heading", { name: "All items" });
  expect(screen.queryByRole("heading", { name: "Go programming" })).toBeNull();
});

test("when Feedling can't be reached, the screen says so and Try again asks again", async () => {
  vi.stubGlobal("fetch", () => Promise.reject(new TypeError("fetch failed")));
  render(TopicFeeds, { id: "go-programming" });
  await screen.findByText("Feedling can't be reached.");

  answer({ topics: [go] });
  await fireEvent.click(screen.getByRole("button", { name: "Try again" }));

  await screen.findByRole("heading", { name: "Go programming" });
  expect(screen.queryByText("Feedling can't be reached.")).toBeNull();
});
