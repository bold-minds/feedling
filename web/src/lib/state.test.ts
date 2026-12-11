import { get } from "svelte/store";
import { afterEach, expect, test, vi } from "vitest";
import {
  feeds,
  loadFailed,
  loadFeeds,
  loadTopics,
  topics,
  topicsFailed,
  unreadTotal,
} from "./state.ts";

const held = [
  { id: "orbit-notes", name: "Orbit Notes", topic: "sky", unread_count: 3 },
];

afterEach(() => vi.unstubAllGlobals());

function answersWithFeeds() {
  // vi is Vitest's fakes helper: stubGlobal replaces the browser's fetch with a canned answer.
  vi.stubGlobal("fetch", () =>
    Promise.resolve(Response.json({ feeds: held, unread_total: 3 })),
  );
}

test("the feeds are not known until they are loaded", () => {
  expect(get(feeds)).toBeNull();
  expect(get(loadFailed)).toBe(false);
});

test("loadFeeds holds your feeds and the unread total", async () => {
  answersWithFeeds();

  await loadFeeds();

  expect(get(feeds)).toEqual(held);
  expect(get(unreadTotal)).toBe(3);
  expect(get(loadFailed)).toBe(false);
});

test("loadFeeds keeps the feeds it had and says it failed when it can't load them", async () => {
  answersWithFeeds();
  await loadFeeds();
  vi.stubGlobal("fetch", () => Promise.reject(new TypeError("fetch failed")));

  await loadFeeds();

  expect(get(feeds)).toEqual(held);
  expect(get(loadFailed)).toBe(true);
});

const fitness = [{ id: "fitness", name: "Fitness", feeds: [] as never[] }];

test("the topics are not known until they are loaded", () => {
  expect(get(topics)).toBeNull();
  expect(get(topicsFailed)).toBe(false);
});

test("loadTopics holds the topics", async () => {
  vi.stubGlobal("fetch", () =>
    Promise.resolve(Response.json({ topics: fitness })),
  );

  await loadTopics();

  expect(get(topics)).toEqual(fitness);
  expect(get(topicsFailed)).toBe(false);
});

test("loadTopics keeps the topics it had and says it failed when it can't load them", async () => {
  vi.stubGlobal("fetch", () =>
    Promise.resolve(Response.json({ topics: fitness })),
  );
  await loadTopics();
  vi.stubGlobal("fetch", () => Promise.reject(new TypeError("fetch failed")));

  await loadTopics();

  expect(get(topics)).toEqual(fitness);
  expect(get(topicsFailed)).toBe(true);
});
