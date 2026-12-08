import { svelte } from "@sveltejs/vite-plugin-svelte";
import { defineConfig } from "vite";

// The Feedling program embeds the built page from internal/routes/dist (public/.gitkeep keeps that folder's
// tracked placeholder when the build empties it).
export default defineConfig({
  plugins: [svelte()],
  build: { outDir: "../internal/routes/dist", emptyOutDir: true },
});
