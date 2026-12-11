import { createBdd } from "playwright-bdd";
import { restartProgram } from "../program.ts";

const { Before } = createBdd();

// Each scenario starts from the Feedling program restarted on empty data: its data is a tmpfs, which a restart
// empties (a step that starts it with feeds, program.ts, empties its seed again once it has started). The programs
// are the ones Docker Compose started from compose.yaml, one folder up.
Before(restartProgram);
