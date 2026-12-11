// The API client: one function per endpoint of the Feedling program, each answering a result rather than throwing.
import { PUBLIC_FEEDLING_API } from "astro:env/client";

export interface Feed {
  id: string;
  name: string;
  topic: string;
  unread_count: number;
}

export interface FeedsAnswer {
  feeds: Feed[];
  unread_total: number;
}

export type Result<T> =
  { ok: true; value: T } | { ok: false; error: "failed" | "unreachable" };

async function get<T>(path: string): Promise<Result<T>> {
  try {
    const res = await fetch(`${PUBLIC_FEEDLING_API}${path}`, {
      signal: AbortSignal.timeout(10_000),
    });
    if (!res.ok) return { ok: false, error: "failed" };
    return { ok: true, value: (await res.json()) as T };
  } catch {
    return { ok: false, error: "unreachable" };
  }
}

export const feeds = {
  list: () => get<FeedsAnswer>("/api/feeds"),
};

export interface TopicFeed {
  id: string;
  name: string;
  about: string;
  subscribed: boolean;
}

export interface Topic {
  id: string;
  name: string;
  feeds: TopicFeed[];
}

export interface TopicsAnswer {
  topics: Topic[];
}

export const topics = {
  list: () => get<TopicsAnswer>("/api/topics"),
};
