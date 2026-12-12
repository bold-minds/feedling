//go:build behavior

// Package behavior_test runs the Gherkin scenarios of what the Feedling program alone serves, against the program
// Docker Compose started from compose.yaml: it starts none, and restarts the program on empty data before each
// scenario.
package behavior_test

import (
	"context"
	"fmt"
	"os/exec"
	"testing"

	"github.com/cucumber/godog"
	"github.com/stretchr/testify/require"
)

func TestFeatures(t *testing.T) {
	suite := godog.TestSuite{
		ScenarioInitializer: func(sc *godog.ScenarioContext) {
			sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
				return ctx, restart(ctx)
			})
			subscribeCallSteps(sc)
		},
		Options: &godog.Options{Format: "pretty", Paths: []string{"."}, TestingT: t, Strict: true},
	}
	require.Zero(t, suite.Run(), "a behavior test failed")
}

// restart gives the Compose program an empty start: its data is a tmpfs, which a restart empties.
func restart(ctx context.Context) error {
	for _, args := range [][]string{
		{"compose", "restart", "--timeout", "1", "program"},
		{"compose", "up", "--wait", "--no-build", "--no-recreate", "program"},
	} {
		cmd := exec.CommandContext(ctx, "docker", args...)
		cmd.Dir = "../.." // the repo's root, where compose.yaml is
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("docker %v: %w: %s", args, err, out)
		}
	}
	return nil
}
