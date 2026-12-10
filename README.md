# Feedling

[![checks](https://github.com/bold-minds/feedling/actions/workflows/checks.yml/badge.svg?branch=main)](https://github.com/bold-minds/feedling/actions/workflows/checks.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

An RSS reader that runs on your own computer: follow feeds from a few topics and read their new items in one stream, in your browser.

## Why

The sites you like publish feeds, but reading them means visiting each site in turn. A feed reader puts every feed in
one stream, and the one many people loved has closed. Feedling is that reader for one person on one computer: pick feeds from a few
topics, read their new items in one stream, and each item counts as read once you scroll past it. Your feeds and what
you have read stay on your computer, with no account to make.

## What it does

At this commit Feedling starts: `task run` starts both of its programs, and the site shows a page headed Feedling.

- Milestone 1, Follow feeds and read them: in progress
  ([milestone](https://github.com/bold-minds/feedling/milestone/1)). Its stories: subscribe to a feed, read all
  items, open a headline. After it, you open Feedling, tap Browse feeds, pick a topic, subscribe to a feed, and read
  every feed in All items, opening a headline to see its summary and Read article.
- Milestone 2, Star, share and catch up: next.
- Milestone 3, Read your way; Milestone 4, Preview and tidy your feeds; Milestone 5, Read offline: after that.

The work is planned on the [project board](https://github.com/orgs/bold-minds/projects/1).

## Requirements

- [Go](https://go.dev) 1.26 or later (see `go.mod`)
- [Node.js](https://nodejs.org) 22
- [Task](https://taskfile.dev) 3

`task setup` installs the rest: the Go modules, golangci-lint, the site's packages and a Chromium for the tests.

## Quick start

```bash
git clone https://github.com/bold-minds/feedling.git
cd feedling
task setup
task run
```

Open http://127.0.0.1:4321 in your browser. You see a page headed Feedling.

## How it works

Feedling is two programs, both on your computer:

| Program | In the repo | Address | What it does |
|---|---|---|---|
| The Feedling site | `web/`: Astro, with Svelte where a page needs it, styled with Tailwind | http://127.0.0.1:4321 | makes each page when your browser asks for it, from Astro's own Node program |
| The Feedling program | `cmd/feedling`, `internal/`: Go, with Fiber | http://127.0.0.1:4380 (its `-addr` flag) | reads your feeds and keeps your items; it gives no pages |

Your browser loads each page from the site, then calls the Feedling program directly, with JSON calls under `/api`,
for your feeds and items. The program answers only on this computer, and only calls from the site's address. It
reads each feed from its site when it starts and every 30 minutes after, and keeps your feeds, items and settings in
`feeds.json`, `items.json` and `settings.json` beside it; each save writes a whole new file, then swaps it in, so a
save never leaves half a file.

At this commit both programs start and answer; the calls, the feeds and the data files come with Milestone 1.

## Development

| Command | What it runs |
|---|---|
| `task setup` | installs the Go modules and golangci-lint, the site's packages and Chromium |
| `task run` | builds the site and starts both programs |
| `task validate` | every check below, in order, with a summary; CI runs it on each pull request and push to main |
| `task lint` | gofmt, golangci-lint, prettier and eslint, and that a README is there |
| `task build` | go build, the go.mod tidy check, astro check and astro build |
| `task unit` | the unit tests: `go test -race` and Vitest |
| `task behavior` | the behavior tests |
| `task e2e` | the end-to-end tests |
| `task coverage` | the unit tests' coverage, at least 80% (`COVERAGE_MIN`) |

Each step of `task validate` also runs on its own.

- **Unit tests** sit beside the code. Go: `_test.go` files. The site: `<name>.test.ts` beside each file in
  `web/src/`, run by Vitest, with a snapshot of what each component renders; a page's test is in `web/tests/pages/`,
  since Astro makes a page of every file in `web/src/pages/`.
- **Behavior tests** are the stories' scenarios in Gherkin, each scenario's Given, When and Then word for word. The
  site's are `web/features/*.feature`, their steps in `web/features/steps/`, run by playwright-bdd in a headless
  browser; the Feedling program's own run by godog, from a test file starting `//go:build behavior`.
- **End-to-end tests** walk a person's path through several stories: `web/e2e/*.spec.ts`, run by Playwright.

The site's behavior and end-to-end tests run on what Playwright's `webServer` list in `web/playwright.config.ts`
starts: the built site and the Feedling program, each on a port of its own, the program in a throwaway folder.

## Non-goals

- **No accounts.** Feedling is for one person: you.
- **No sync between devices.** Each computer keeps its own feeds and items.

## License

MIT. See [LICENSE](LICENSE).
