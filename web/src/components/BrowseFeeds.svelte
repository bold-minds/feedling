<script lang="ts">
  import { onMount } from "svelte";
  import { loadTopics, topics, topicsFailed } from "../lib/state.ts";

  // "1 feed", "2 feeds": the platform's plural rules say which word a count takes.
  const plural = new Intl.PluralRules("en");
  const feedWord: Partial<Record<Intl.LDMLPluralRule, string>> = {
    one: "feed",
  };
  const feedCount = (n: number) =>
    `${String(n)} ${feedWord[plural.select(n)] ?? "feeds"}`;

  onMount(loadTopics);
</script>

<h1 class="mx-5 mt-6 mb-5 text-4xl font-extrabold tracking-tight">
  Browse feeds
</h1>

{#if $topicsFailed}
  <div class="mx-4 flex flex-col items-center gap-3 text-center">
    <p>Feedling can't be reached.</p>
    <button
      class="rounded-xl bg-brand px-5 py-3 font-semibold text-white"
      onclick={loadTopics}
    >
      Try again
    </button>
  </div>
{:else if $topics}
  <ul class="mx-4 grid list-none grid-cols-2 gap-3 p-0">
    {#each $topics as topic (topic.id)}
      <li class="rounded-2xl border border-line bg-white">
        <a class="block p-4" href={`/browse/${topic.id}`}>
          <b class="block text-lg font-semibold">{topic.name}</b>
          <small class="mt-1 block text-muted">
            {feedCount(topic.feeds.length)}
          </small>
        </a>
      </li>
    {/each}
  </ul>
{/if}
