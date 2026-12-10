// Where the tests find the Feedling program: the address compose.yaml publishes it at on 127.0.0.1.
export const programPort = process.env.PROGRAM_PORT ?? "4398";
export const programAddress = `http://127.0.0.1:${programPort}`;
