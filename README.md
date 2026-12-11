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

At this commit you open Feedling with no feeds yet and it welcomes you: "Welcome to Feedling", "Pick a few feeds to
start reading." and one Browse feeds button. Tap it and Browse feeds shows the twelve topics that come with the app, each
with its number of feeds: Go programming 19, AI & agents 42, Software architecture 50, Startups & SaaS 40, Web
performance & front-end 44, Homelab & self-hosting 26, Personal finance 43, Motorcycles 33, Drums & music 29, Mind &
mental health 34, Fitness 26 and Retro gaming & VR 32. The 418 feeds are in `internal/subscriptions/topics.json`.
Tap a topic and it opens at its own address, `/browse/<topic>` (for example `/browse/go-programming`), listing its
feeds, each with its name, its one line, which wraps instead of being cut off, and a Subscribe button; a feed you
already follow shows "Subscribed" in place of Subscribe. Subscribe doesn't do anything yet, though the program can
now read a feed: given a feed's web address it fetches it and reads its RSS or Atom into items, each with a title, a
summary cleaned of anything unsafe, a link and a time. An address the site doesn't know shows the All items screen.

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
- [Docker](https://www.docker.com) with Compose v2, for the behavior and end-to-end tests

`task setup` installs the rest: the Go modules, golangci-lint, the site's packages and a Chromium for the tests.

## Quick start

```bash
git clone https://github.com/bold-minds/feedling.git
cd feedling
task setup
task run
```

Open http://127.0.0.1:4321 in your browser. The first time, with no feeds, you see Feedling's logo line, All items and
a welcome card with a Browse feeds button, which opens http://127.0.0.1:4321/browse, the topics.

## How it works

Feedling is two programs, both on your computer:

| Program              | In the repo                                                            | Address                                  | What it does                                                                 |
| -------------------- | ---------------------------------------------------------------------- | ---------------------------------------- | ---------------------------------------------------------------------------- |
| The Feedling site    | `web/`: Astro, with Svelte where a page needs it, styled with Tailwind | http://127.0.0.1:4321                    | makes each page when your browser asks for it, from Astro's own Node program |
| The Feedling program | `cmd/feedling`, `internal/`: Go, with Fiber                            | http://127.0.0.1:4380 (its `-addr` flag) | reads your feeds and keeps your items; it gives no pages                     |

Your browser loads each page from the site, then calls the Feedling program directly, with JSON calls under `/api`,
for your feeds and items. The program answers only on this computer, and only calls from the site's address. It
reads each feed from its site when it starts and every 30 minutes after, and keeps your feeds, items and settings in
`feeds.json`, `items.json` and `settings.json` beside it; each save writes a whole new file, then swaps it in, so a
save never leaves half a file.

At this commit the program reads `feeds.json` from its data folder when it starts (`-data`, the folder it runs in by
default; none the first time) and answers two calls, `GET /api/feeds`, with your feeds and the unread total, and `GET /api/topics`, with the twelve
topics that come with the app, their feeds and whether you have each, to the site's address only (`-site`, http://127.0.0.1:4321 by default). The rest of the calls, reading feeds and the other
data files come with the rest of Milestone 1. Reading a feed is `internal/feedreader`, which the calls don't use yet:
it reads RSS and Atom with [gofeed](https://github.com/mmcdole/gofeed), cleans each summary with
[bluemonday](https://github.com/microcosm-cc/bluemonday), gives up on a site after 15 seconds, and fails with
`feedreader.ErrUnreachable` when the site doesn't answer or sends no feed. It can be pointed at a local copy of the
feed sites instead of the web (the tests do).

## Development

| Command         | What it runs                                                                                  |
| --------------- | --------------------------------------------------------------------------------------------- |
| `task setup`    | installs the Go modules and golangci-lint, the site's packages and Chromium                   |
| `task run`      | builds the site and starts both programs directly, for a quick look                           |
| `task validate` | every check below, in order, with a summary; CI runs it on each pull request and push to main |
| `task lint`     | gofmt, golangci-lint, prettier and eslint, and that a README is there                         |
| `task build`    | go build, the go.mod tidy check, astro check and astro build                                  |
| `task unit`     | the unit tests: `go test -race` and Vitest                                                    |
| `task behavior` | the behavior tests, against both programs started by Docker Compose                           |
| `task e2e`      | the end-to-end tests, against both programs started by Docker Compose                         |
| `task coverage` | the unit tests' coverage, at least 80% (`COVERAGE_MIN`)                                       |

Each step of `task validate` also runs on its own.

- **Unit tests** sit beside the code. Go: `_test.go` files. The site: `<name>.test.ts` beside each file in
  `web/src/`, run by Vitest, with a snapshot of what each component renders; a page's test is in `web/tests/pages/`,
  since Astro makes a page of every file in `web/src/pages/`.
- **Behavior tests** are the stories' scenarios in Gherkin, each scenario's Given, When and Then word for word. The
  site's are `web/features/*.feature`, their steps in `web/features/steps/`, run by playwright-bdd in a headless
  browser; the Feedling program's own run by godog, from `internal/behavior/`.
- **End-to-end tests** walk a person's path through several stories: `web/e2e/*.spec.ts`, run by Playwright.

Unit tests need no program. The behavior and end-to-end tests run against the real programs, which Docker Compose
starts from `compose.yaml` (each built from its own Dockerfile, the site on 4321 and the Feedling program on 4398,
its data on a tmpfs, and a local copy of the feed sites on 4399); `task behavior` and `task e2e` bring them up and
down. The local copy of the feed sites (`internal/behavior/test-feed-sites`, which only the tests use) serves the files
under its `sites` folder by host and path, so a feed at `https://go.dev/blog/feed.atom` is
`internal/behavior/test-feed-sites/sites/go.dev/blog/feed.atom`; a file with a sibling of the same name plus `.answer`, holding `slow`, `none`
or `cut`, answers slowly, not at all, or cut off halfway. Each scenario begins with the Feedling
program restarted on empty data. A scenario that needs feeds already followed puts a throwaway `feeds.json` in the
`/seed` folder of the program's container (a volume `compose.yaml` adds for the tests; the app's image has none) and
restarts the program, which starts with a copy of it in its data folder (`web/features/program.ts`); the seed is
emptied again once the program has started. To run one test alone, put `scripts/programs.sh` before its command.

## Non-goals

- **No accounts.** Feedling is for one person: you.
- **No sync between devices.** Each computer keeps its own feeds and items.

## License

MIT. See [LICENSE](LICENSE).
