import { expect, test } from "@playwright/test";
import { spawn } from "node:child_process";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

// Starts the installed feedling program, as people do, in a throwaway folder (its data files land there), and
// resolves with the address it says it opened. stop() ends it with an interrupt, as Ctrl-C does.
async function startFeedling() {
  const folder = mkdtempSync(join(tmpdir(), "feedling-"));
  const program = spawn("feedling", ["-addr", "127.0.0.1:0"], { cwd: folder });
  const exited = new Promise<void>((done) =>
    program.once("close", () => done()),
  );
  const address = await new Promise<string>((found, failed) => {
    let said = "";
    program.once("error", (err) => {
      failed(new Error(`feedling did not start: ${err.message}`));
    });
    program.once("close", () => {
      failed(new Error(`feedling stopped before it opened: ${said}`));
    });
    program.stdout.on("data", (chunk: Buffer) => {
      said += chunk.toString();
      const line = /Feedling is open at (http:\/\/\S+)/.exec(said);
      if (line?.[1]) found(line[1]);
    });
  });
  const stop = async () => {
    program.kill("SIGINT");
    await exited;
    rmSync(folder, { recursive: true, force: true });
  };
  return { address, stop };
}

test("feedling opens at its address", async ({ page }) => {
  const feedling = await startFeedling();
  try {
    await page.goto(feedling.address);
    await expect(page.getByRole("heading", { name: "Feedling" })).toBeVisible();
  } finally {
    await feedling.stop();
  }
});
