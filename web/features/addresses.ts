// Where the tests start the Feedling site and the Feedling program: each on a port of its own.
export const sitePort = process.env.SITE_PORT ?? "4399";
export const programPort = process.env.PROGRAM_PORT ?? "4398";
export const programAddress = `http://127.0.0.1:${programPort}`;
