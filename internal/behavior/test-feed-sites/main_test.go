// A main package's tests sit inside it: handler and run are not exported, and nothing can import a main package.
package main

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const slowBy = 200 * time.Millisecond

// sites are saved feeds by host and path, and how some of them answer.
var sites = fstest.MapFS{
	"go.dev/blog/feed.atom":       {Data: []byte("<feed>The Go Blog</feed>")},
	"slow.example/feed":           {Data: []byte("<feed>slow</feed>")},
	"slow.example/feed.answer":    {Data: []byte("slow\n")},
	"down.example/feed":           {Data: []byte("<feed>down</feed>")},
	"down.example/feed.answer":    {Data: []byte("none")},
	"cutoff.example/feed":         {Data: []byte("<feed>this feed is cut off halfway</feed>")},
	"cutoff.example/feed.answer":  {Data: []byte("cut")},
	"strange.example/feed":        {Data: []byte("<feed>strange</feed>")},
	"strange.example/feed.answer": {Data: []byte("sideways")},
}

func get(t *testing.T, path string) (*http.Response, error) {
	t.Helper()
	server := httptest.NewServer(handler(sites, slowBy))
	t.Cleanup(server.Close)
	return http.Get(server.URL + path)
}

func TestHandlerServesAFeedByItsHostAndPath(t *testing.T) {
	res, err := get(t, "/go.dev/blog/feed.atom?page=2")
	require.NoError(t, err)
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.Equal(t, "<feed>The Go Blog</feed>", string(body))
}

func TestHandlerAnswersNotFoundForAFeedItDoesNotHold(t *testing.T) {
	for _, path := range []string{"/go.dev/blog/nothing", "/", "/go.dev/blog/%2e%2e/%2e%2e/main.go"} {
		res, err := get(t, path)
		require.NoError(t, err, path)
		res.Body.Close()
		assert.Equal(t, http.StatusNotFound, res.StatusCode, path)
	}
}

func TestHandlerHoldsASlowAnswerBack(t *testing.T) {
	start := time.Now()
	res, err := get(t, "/slow.example/feed")
	require.NoError(t, err)
	defer res.Body.Close()
	assert.GreaterOrEqual(t, time.Since(start), slowBy)
	assert.Equal(t, http.StatusOK, res.StatusCode)
}

func TestHandlerGivesNoAnswerAtAll(t *testing.T) {
	res, err := get(t, "/down.example/feed")
	if err == nil {
		res.Body.Close()
	}
	require.Error(t, err)
}

func TestHandlerCutsAnAnswerOffHalfway(t *testing.T) {
	res, err := get(t, "/cutoff.example/feed")
	require.NoError(t, err)
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
	assert.Equal(t, "<feed>this feed is c", string(body))
}

func TestHandlerAnswersAnAnswerItDoesNotKnowAsAnErrorOfItsOwn(t *testing.T) {
	res, err := get(t, "/strange.example/feed")
	require.NoError(t, err)
	res.Body.Close()
	assert.Equal(t, http.StatusInternalServerError, res.StatusCode)
}

func TestRunServesTheFolderItIsGivenUntilItsContextIsDone(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "go.dev", "blog"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.dev", "blog", "feed.atom"), []byte("<feed/>"), 0o600))
	ctx, cancel := context.WithCancel(t.Context())
	logs, logw := io.Pipe()
	code := make(chan int, 1)
	go func() { code <- run(ctx, []string{"-addr", "127.0.0.1:0", "-dir", dir}, logw) }()
	line, err := bufio.NewReader(logs).ReadString('\n')
	require.NoError(t, err)
	go io.Copy(io.Discard, logs)
	addr := regexp.MustCompile(`addr=(\S+)`).FindStringSubmatch(line)
	require.NotNil(t, addr, "the first log line names no address: %q", line)
	res, err := http.Get("http://" + addr[1] + "/go.dev/blog/feed.atom")
	require.NoError(t, err)
	res.Body.Close()
	assert.Equal(t, http.StatusOK, res.StatusCode)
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
