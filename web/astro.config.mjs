import node from "@astrojs/node";
import svelte from "@astrojs/svelte";
import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "astro/config";

// The site is its own program: Astro renders on demand and the Node adapter's standalone mode starts its own server
// (`node dist/server/entry.mjs`), so no other program serves or embeds it. Svelte is for the interactive parts.
// Tailwind v4 runs as a Vite plugin; src/styles/global.css holds `@import "tailwindcss";` and the design tokens in
// `@theme`, and the layout imports it.
export default defineConfig({
  output: "server",
  adapter: node({ mode: "standalone" }),
  integrations: [svelte()],
  vite: { plugins: [tailwindcss()] },
});
