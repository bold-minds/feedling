// App state: what the screens show, as Svelte stores, and the actions that change it.
import { writable } from "svelte/store";
import { feeds as api, type Feed } from "./api.ts";

/** Your feeds; null until they have been loaded. */
export const feeds = writable<Feed[] | null>(null);
/** The unread items in All items. */
export const unreadTotal = writable(0);
/** Whether the last load of your feeds failed. */
export const loadFailed = writable(false);

/** Loads your feeds and the unread total, keeping what it had when the program can't be reached. */
export async function loadFeeds(): Promise<void> {
  const result = await api.list();
  loadFailed.set(!result.ok);
  if (result.ok) {
    feeds.set(result.value.feeds);
    unreadTotal.set(result.value.unread_total);
  }
}
