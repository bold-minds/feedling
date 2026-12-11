import { execFile } from "node:child_process";
import { promisify } from "node:util";

const run = promisify(execFile);
const cwd = "..";

/** Restarts the Feedling program Docker Compose started: its data is a tmpfs, so it begins empty but for the seed. */
export async function restartProgram(): Promise<void> {
  await run("docker", ["compose", "restart", "--timeout", "1", "program"], {
    cwd,
  });
  await run(
    "docker",
    ["compose", "up", "--wait", "--no-build", "--no-recreate", "program"],
    { cwd },
  );
}

// The program's /seed folder (compose.yaml says why) holds the throwaway file a test starts the program with: the
// program copies the .json files in it into its data folder each time it starts. The folder belongs to root.
async function inSeed(script: string, input = ""): Promise<void> {
  const call = run(
    "docker",
    ["compose", "exec", "-T", "-u", "root", "program", "sh", "-c", script],
    { cwd },
  );
  call.child.stdin?.end(input);
  await call;
}

/** A feed you follow, as feeds.json holds it at this commit (internal/store.Feed). */
export type SeedFeed = { id: string; name: string; topic: string };

/**
 * Starts the Feedling program with feeds.json already holding these feeds. The seed is emptied again once the program
 * has started, so every later restart, here or in another test, is empty.
 */
export async function startWith(feeds: SeedFeed[]): Promise<void> {
  await inSeed("cat > /seed/feeds.json", JSON.stringify(feeds));
  try {
    await restartProgram();
  } finally {
    await inSeed("rm -f /seed/*.json");
  }
}
