import { fireEvent, render, screen } from "@testing-library/svelte";
import { get } from "svelte/store";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { feeds, loadFailed } from "../lib/state.ts";
import AllItems from "./AllItems.svelte";

beforeEach(() => {
  feeds.set(null);
  loadFailed.set(false);
});
afterEach(() => vi.unstubAllGlobals());

function answer(body: unknown) {
  vi.stubGlobal("fetch", () => Promise.resolve(Response.json(body)));
}

test("with no feeds yet, the first screen welcomes you and has one Browse feeds button", async () => {
  answer({ feeds: [], unread_total: 0 });

  const { container } = render(AllItems);

  await screen.findByText("Welcome to Feedling");
  expect(container).toMatchSnapshot();
  expect(screen.getByRole("heading", { name: "All items" })).toBeTruthy();
  expect(screen.getByText("Pick a few feeds to start reading.")).toBeTruthy();
  expect(screen.getAllByRole("button", { name: "Browse feeds" })).toHaveLength(
    1,
  );
});

test("tapping Browse feeds goes to the Browse feeds address", async () => {
  answer({ feeds: [], unread_total: 0 });
  const assign = vi.fn();
  vi.stubGlobal("location", { assign });
  render(AllItems);

  await fireEvent.click(
    await screen.findByRole("button", { name: "Browse feeds" }),
  );

  expect(assign).toHaveBeenCalledWith("/browse");
});

test("with feeds, the first screen shows All items without the welcome", async () => {
  answer({
    feeds: [
      { id: "orbit-notes", name: "Orbit", topic: "sky", unread_count: 1 },
    ],
    unread_total: 1,
  });

  render(AllItems);

  await vi.waitFor(() => {
    expect(get(feeds)).toHaveLength(1);
  });
  expect(screen.queryByText("Welcome to Feedling")).toBeNull();
  expect(screen.getByRole("heading", { name: "All items" })).toBeTruthy();
});

test("when Feedling can't be reached, the screen says so and Try again asks again", async () => {
  vi.stubGlobal("fetch", () => Promise.reject(new TypeError("fetch failed")));
  render(AllItems);
  await screen.findByText("Feedling can't be reached.");

  answer({ feeds: [], unread_total: 0 });
  await fireEvent.click(screen.getByRole("button", { name: "Try again" }));

  await screen.findByText("Welcome to Feedling");
  expect(screen.queryByText("Feedling can't be reached.")).toBeNull();
});
