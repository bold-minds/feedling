import node from "@astrojs/node";
import svelte from "@astrojs/svelte";
import tailwindcss from "@tailwindcss/vite";
import { defineConfig, envField } from "astro/config";

// The site is its own program: Astro renders on demand and the Node adapter's standalone mode starts its own server
// (`node dist/server/entry.mjs`), so no other program serves or embeds it. Svelte is for the interactive parts.
// Tailwind v4 runs as a Vite plugin; src/styles/global.css holds `@import "tailwindcss";` and the design tokens in
// `@theme`, and the layout imports it. The server's dependencies are bundled into dist (`ssr.noExternal`), so the
// Docker image holds dist alone (web/Dockerfile); a dependency with a native part can't be bundled: leave it out.
// The settings the site reads (astro:env) are declared here once.
export default defineConfig({
  env: {
    schema: {
      PUBLIC_FEEDLING_API: envField.string({
        context: "client",
        access: "public",
        default: "http://127.0.0.1:4380",
      }),
    },
  },
  output: "server",
  adapter: node({ mode: "standalone" }),
  integrations: [svelte()],
  vite: { plugins: [tailwindcss()], ssr: { noExternal: true } },
});
