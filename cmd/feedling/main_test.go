// A main package's tests sit inside it: run is not exported, and nothing can import a main package.
package main

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunAnswersAtItsAddressUntilItsContextIsDone(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	logs, logw := io.Pipe()
	code := make(chan int, 1)
	go func() { code <- run(ctx, []string{"-addr", "127.0.0.1:0"}, logw) }()
	line, err := bufio.NewReader(logs).ReadString('\n')
	require.NoError(t, err)
	go io.Copy(io.Discard, logs)
	addr := regexp.MustCompile(`addr=(\S+)`).FindStringSubmatch(line)
	require.NotNil(t, addr, "the first log line names no address: %q", line)
	res, err := http.Get("http://" + addr[1] + "/")
	require.NoError(t, err)
	res.Body.Close()
	cancel()
	assert.Equal(t, 0, <-code)
}

func TestRunFailsWhenItsAddressIsTaken(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()
	assert.Equal(t, 1, run(t.Context(), []string{"-addr", ln.Addr().String()}, io.Discard))
}

func TestRunRefusesAFlagItDoesNotKnow(t *testing.T) {
	assert.Equal(t, 2, run(t.Context(), []string{"-nope"}, io.Discard))
}

func TestRunFailsWhenItsDataFolderHoldsFeedsItCannotRead(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "feeds.json"), []byte("{not json"), 0o600))
	assert.Equal(t, 1, run(t.Context(), []string{"-addr", "127.0.0.1:0", "-data", dir}, io.Discard))
}
