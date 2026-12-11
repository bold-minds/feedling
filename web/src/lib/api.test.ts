import { afterEach, expect, test, vi } from "vitest";
import { feeds } from "./api.ts";

// The program's address comes from the site's settings (astro:env), as the build sets it.
vi.mock("astro:env/client", () => ({
  PUBLIC_FEEDLING_API: "http://feedling.test:9000",
}));

afterEach(() => vi.unstubAllGlobals());

test("feeds.list returns your feeds and the unread total the program answers", async () => {
  const answer = {
    feeds: [
      {
        id: "the-slow-rail",
        name: "The Slow Rail",
        topic: "trains-and-travel",
        unread_count: 2,
      },
    ],
    unread_total: 2,
  };
  const fetched = vi.fn(() => Promise.resolve(Response.json(answer)));
  vi.stubGlobal("fetch", fetched);

  expect(await feeds.list()).toEqual({ ok: true, value: answer });
  const [url, init] = fetched.mock.calls[0] as unknown as [string, RequestInit];
  expect(url).toBe("http://feedling.test:9000/api/feeds");
  expect(init.signal).toBeInstanceOf(AbortSignal);
});

test("feeds.list says the program failed when it answers with an error", async () => {
  vi.stubGlobal("fetch", () =>
    Promise.resolve(new Response("{}", { status: 500 })),
  );

  expect(await feeds.list()).toEqual({ ok: false, error: "failed" });
});

test("feeds.list says the program can't be reached when the call doesn't get through", async () => {
  vi.stubGlobal("fetch", () => Promise.reject(new TypeError("fetch failed")));

  expect(await feeds.list()).toEqual({ ok: false, error: "unreachable" });
});
