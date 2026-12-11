<script lang="ts">
  import { onMount } from "svelte";
  import { feeds, loadFailed, loadFeeds } from "../lib/state.ts";

  onMount(loadFeeds);
</script>

<h1 class="mx-5 mt-6 mb-5 text-4xl font-extrabold tracking-tight">All items</h1>

{#if $loadFailed}
  <div class="mx-4 flex flex-col items-center gap-3 text-center">
    <p>Feedling can't be reached.</p>
    <button
      class="rounded-xl bg-brand px-5 py-3 font-semibold text-white"
      onclick={loadFeeds}
    >
      Try again
    </button>
  </div>
{:else if $feeds?.length === 0}
  <section
    class="mx-4 mt-2 flex flex-col items-center gap-1.5 rounded-2xl border border-line bg-white p-8 text-center"
  >
    <h2 class="text-xl font-bold">Welcome to Feedling</h2>
    <p class="text-muted">Pick a few feeds to start reading.</p>
    <button
      class="mt-4 h-13 self-stretch rounded-xl bg-brand text-lg font-semibold text-white"
      onclick={() => {
        location.assign("/browse");
      }}
    >
      Browse feeds
    </button>
  </section>
{/if}
