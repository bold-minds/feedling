#!/usr/bin/env bash
# The app's checks, the same on a laptop and in CI.
#   scripts/checks.sh <step>...   run these steps in order: lint build unit behavior e2e coverage
# Settings come from the environment; the Taskfile passes its vars (`task validate COVERAGE_MIN=85`): COVERAGE_MIN,
# TEST_TIMEOUT, WEB_DIR (the site's folder) and COVERAGE_EXCLUDE (Go paths left out of coverage: wiring).
# A step checks Go when go.mod is at the root and the site when $WEB_DIR/package.json is there. The behavior and e2e
# steps need Docker with Compose v2 when the repo has a compose.yaml.
set -u
cd "$(dirname "$0")/.." || exit 2
COVERAGE_MIN="${COVERAGE_MIN:-80}" TEST_TIMEOUT="${TEST_TIMEOUT:-10m}" WEB_DIR="${WEB_DIR:-web}"
COVERAGE_EXCLUDE="${COVERAGE_EXCLUDE:-/cmd/}"
STEPS="lint build unit behavior e2e coverage"
OUT=.checks # this run's coverage files; gitignored
passed=0 failed=0 skipped=0 fixes=() unit_ran="" start="$(date +%s)"

# check <label> <command>...: one check; its output shown when it fails, its notes (fd 3) always.
check() {
  local label="$1" log notes rc
  shift
  log="$(mktemp)" notes="$(mktemp)"
  if "$@" >"$log" 2>&1 3>"$notes"; then
    rc=0 passed=$((passed + 1)) && echo "  ✅ $label"
  else
    rc=1 failed=$((failed + 1)) && echo "  ❌ $label" && sed 's/^/       /' "$log" && fixes+=("$label (task $step)")
  fi
  sed 's/^/     ℹ️  /' "$notes"
  rm -f "$log" "$notes"
  return "$rc"
}
skip() { skipped=$((skipped + 1)) && echo "  ⏭️  $1: $2"; }
note() { echo "$*" >&3; }

has_go() { [ -f go.mod ]; }
has_web() { [ -f "$WEB_DIR/package.json" ]; }
web() { (cd "$WEB_DIR" && "$@"); }
tagged() { git ls-files -co --exclude-standard -- '*_test.go' | xargs -r grep -lE "^//go:build .*\b$1\b" | xargs -r -n1 dirname | sort -u | sed 's#^#./#'; }
has_files() { compgen -G "$1" >/dev/null; }

gofmt_clean() { local bad; bad="$(git ls-files -co --exclude-standard -- '*.go' | xargs -r gofmt -l)"; [ -z "$bad" ] || { echo "run gofmt -w on:"; echo "$bad"; return 1; }; }
readme() { [ -f README.md ] || { echo "no README.md: say what the app is and how to start it"; return 1; }; }

step_lint() {
  if has_go; then check "go: gofmt" gofmt_clean; check "go: golangci-lint" golangci-lint run ./...; else skip go "no go.mod"; fi
  if has_web; then
    check "web: prettier" web npx prettier --check .
    check "web: eslint" web sh -c 'npx astro sync && npx eslint . --max-warnings 0'
  else skip web "no $WEB_DIR/package.json"; fi
  check "docs: README.md" readme
}

step_build() {
  if has_go; then check "go: build" go build ./...; check "go: go.mod tidy" go mod tidy -diff; else skip go "no go.mod"; fi
  if has_web; then check "web: astro check" web npx astro check; check "web: astro build" web npx astro build
  else skip web "no $WEB_DIR/package.json"; fi
}

go_unit() {
  mkdir -p "$OUT" && go test -race -shuffle=on -timeout "$TEST_TIMEOUT" -covermode=atomic -coverprofile="$OUT/go.out" ./...
}
web_unit() {
  rm -rf "$OUT/web-coverage" && web npx vitest run --coverage --coverage.reporter=json-summary \
    --coverage.reporter=text --coverage.reportsDirectory="$PWD/$OUT/web-coverage"
}
web_unit_tests() { has_web && [ -n "$(find "$WEB_DIR/src" "$WEB_DIR/tests" -name '*.test.ts' 2>/dev/null | head -1)" ]; }
step_unit() {
  unit_ran=1
  if has_go; then check "go: unit tests (race)" go_unit; else skip go "no go.mod"; fi
  if web_unit_tests; then check "web: unit tests (vitest)" web_unit; else skip web "no *.test.ts in $WEB_DIR/"; fi
}

# Behavior and e2e tests run against the app's programs, started by Docker Compose from compose.yaml (built from their
# Dockerfiles, waited on until healthy) and taken down after. Each test restarts the program it needs on empty data
# (see compose.yaml); no test starts a program. Without a compose.yaml (a command-line app) the tests run alone.
has_compose() { [ -f compose.yaml ]; }
compose_up() { compose_on=1 && docker compose up --build --wait --quiet-pull --detach; }
compose_down() { [ -z "${compose_on:-}" ] || docker compose down --volumes --remove-orphans >/dev/null 2>&1; compose_on=""; }
trap compose_down EXIT
# programs <are there tests?> <run them>: the programs up around the tests of one kind, when there are some.
programs() {
  if has_compose && "$1"; then
    if check "compose: programs up" compose_up; then "$2"; else skip "tests" "the programs did not come up"; fi
    compose_down
  else "$2"; fi
}

# go_tagged <tag>: the Go tests of one kind, each test file starting `//go:build <tag>`.
go_tagged() { tagged "$1" | xargs -r go test -count=1 -v -timeout "$TEST_TIMEOUT" -tags "$1"; }
go_behavior_here() { has_go && [ -n "$(tagged behavior)" ]; }
web_behavior_here() { has_web && has_files "$WEB_DIR/features/*.feature"; }
behavior_here() { go_behavior_here || web_behavior_here; }
behavior_tests() {
  if go_behavior_here; then check "go: behavior tests (godog)" go_tagged behavior
  else skip "go: behavior" "no Go test file starts with //go:build behavior"; fi
  if web_behavior_here; then
    check "web: behavior tests (playwright-bdd)" web sh -c 'npx bddgen && npx playwright test --project behavior'
  else skip "web: behavior" "no $WEB_DIR/features/*.feature"; fi
}
step_behavior() { programs behavior_here behavior_tests; }
go_e2e_here() { has_go && [ -n "$(tagged e2e)" ]; }
web_e2e_here() { has_web && has_files "$WEB_DIR/e2e/*.spec.ts"; }
e2e_here() { go_e2e_here || web_e2e_here; }
e2e_tests() {
  if go_e2e_here; then check "go: e2e tests" go_tagged e2e
  else skip "go: e2e" "no Go test file starts with //go:build e2e"; fi
  if web_e2e_here; then check "web: e2e tests (playwright)" web npx playwright test --project e2e
  else skip "web: e2e" "no $WEB_DIR/e2e/*.spec.ts"; fi
}
step_e2e() { programs e2e_here e2e_tests; }

# Coverage counts the unit tests; run alone, it runs them first.
go_coverage() {
  [ -n "$unit_ran" ] || go_unit >/dev/null 2>&1 || { echo "the unit tests fail: run task unit"; return 1; }
  grep -vE "$COVERAGE_EXCLUDE" "$OUT/go.out" >"$OUT/go-cover.counted"
  [ "$(wc -l <"$OUT/go-cover.counted")" -gt 1 ] || { note "no Go statements to count"; return 0; }
  local total
  total="$(go tool cover -func="$OUT/go-cover.counted" | awk '/^total:/ { sub("%", "", $3); print $3 }')"
  note "Go coverage ${total}% (needs ${COVERAGE_MIN}%)"
  awk -v t="$total" -v m="$COVERAGE_MIN" 'BEGIN { exit !(t >= m) }' && return 0
  echo "Go coverage ${total}% is below ${COVERAGE_MIN}%. The least-covered functions:"
  go tool cover -func="$OUT/go-cover.counted" | grep -v '^total:' | sort -k3 -n | head -10
  return 1
}
web_coverage() {
  [ -n "$unit_ran" ] || web_unit >/dev/null 2>&1 || { echo "the unit tests fail: run task unit"; return 1; }
  node -e '
    const t = require(process.argv[1]).total, min = Number(process.argv[2]);
    const low = ["lines", "statements", "functions", "branches"].filter((k) => t[k].pct < min);
    console.log(`web coverage: lines ${t.lines.pct}%, branches ${t.branches.pct}% (needs ${min}% each)`);
    if (low.length) { console.log(`below ${min}%: ${low.join(", ")}`); process.exit(1); }
  ' "$PWD/$OUT/web-coverage/coverage-summary.json" "$COVERAGE_MIN"
}
step_coverage() {
  if has_go; then check "go: coverage ≥ ${COVERAGE_MIN}%" go_coverage; else skip go "no go.mod"; fi
  if web_unit_tests; then check "web: coverage ≥ ${COVERAGE_MIN}%" web_coverage; else skip web "no *.test.ts in $WEB_DIR/"; fi
}

[ "$#" -gt 0 ] || { echo "usage: scripts/checks.sh <step>... (steps: $STEPS)"; exit 2; }
for step in "$@"; do case " $STEPS " in *" $step "*) ;; *) echo "unknown step: $step (steps: $STEPS)"; exit 2 ;; esac; done
echo "🚀 Checks: $* | coverage min ${COVERAGE_MIN}%"
for step in "$@"; do
  echo && echo "▶ $step" && "step_$step"
done
secs=$(($(date +%s) - start))
echo
echo "📈 Summary: $*"
echo "   ✅ Passed:   $passed"
echo "   ❌ Failed:   $failed"
echo "   ⏭️  Skipped:  $skipped"
echo "   ⏱️  Time:     $((secs / 60))m $((secs % 60))s"
if [ "$failed" -eq 0 ]; then echo "🎉 All checks passed."; else
  echo "💥 Fix these, then run them again:"
  for f in "${fixes[@]}"; do echo "   ❌ $f"; done
  exit 1
fi
