import { execFile } from "node:child_process";
import { promisify } from "node:util";
import { createBdd } from "playwright-bdd";

const run = promisify(execFile);
const { Before } = createBdd();

// Each scenario starts from the Feedling program restarted on empty data: its data is a tmpfs, which a restart
// empties. The programs are the ones Docker Compose started from compose.yaml, one folder up.
Before(async () => {
  const cwd = "..";
  await run("docker", ["compose", "restart", "--timeout", "1", "program"], {
    cwd,
  });
  await run(
    "docker",
    ["compose", "up", "--wait", "--no-build", "--no-recreate", "program"],
    { cwd },
  );
});
