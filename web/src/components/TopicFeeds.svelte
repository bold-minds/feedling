<script lang="ts">
  import { onMount } from "svelte";
  import { loadTopics, topics, topicsFailed } from "../lib/state.ts";
  import AllItems from "./AllItems.svelte";

  let { id }: { id: string } = $props();
  const topic = $derived($topics?.find((t) => t.id === id));

  onMount(loadTopics);
</script>

{#if $topicsFailed}
  <div class="mx-4 mt-6 flex flex-col items-center gap-3 text-center">
    <p>Feedling can't be reached.</p>
    <button
      class="rounded-xl bg-brand px-5 py-3 font-semibold text-white"
      onclick={loadTopics}
    >
      Try again
    </button>
  </div>
{:else if $topics && !topic}
  <!-- An address Feedling doesn't have shows All items (the Router's rule, as for every other address). -->
  <AllItems />
{:else if topic}
  <h1 class="mx-5 mt-6 mb-5 text-4xl font-extrabold tracking-tight">
    {topic.name}
  </h1>
  <ul
    class="mx-4 list-none overflow-hidden rounded-2xl border border-line bg-white p-0"
  >
    {#each topic.feeds as feed (feed.id)}
      <li class="border-b border-line px-4 py-3.5 last:border-b-0">
        <b class="block text-base font-semibold">{feed.name}</b>
        <span class="mt-1 block text-sm wrap-break-word text-muted">
          {feed.about}
        </span>
        <div class="mt-3">
          {#if feed.subscribed}
            <span class="text-sm font-semibold text-muted">Subscribed</span>
          {:else}
            <button
              type="button"
              aria-label="Subscribe to {feed.name}"
              class="h-9 rounded-full bg-brand/10 px-4 text-sm font-semibold text-brand"
            >
              Subscribe
            </button>
          {/if}
        </div>
      </li>
    {/each}
  </ul>
{/if}
