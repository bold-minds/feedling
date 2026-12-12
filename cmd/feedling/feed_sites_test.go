package main

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// goBlogItems is The Go Blog's feed as the feed sites answer it, as JSON items.
const goBlogItems = `[{"title":"Testing time","summary":"","link":"https://go.dev/blog/testing-time",` +
	`"time":"2026-06-18T16:00:00Z"}]`

// subscribe asks the program at addr to follow The Go Blog, and returns the answer's status and body.
func subscribe(t *testing.T, addr string) (int, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://"+addr+"/api/feeds",
		strings.NewReader(`{"feed":"the-go-blog"}`))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return res.StatusCode, string(body)
}

func Test_run_WithFeedSites_Succeeds(t *testing.T) {
	t.Parallel()

	// Arrange
	sites := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/go.dev/blog/feed.atom", r.URL.Path)
		_, err := w.Write([]byte(goBlogItems))
		assert.NoError(t, err)
	}))
	t.Cleanup(sites.Close)
	data := t.TempDir()
	ctx, cancel := context.WithCancel(t.Context())
	logs, logw := io.Pipe()
	code := make(chan int, 1)
	args := []string{"-addr", "127.0.0.1:0", "-data", data, "-feed-sites", sites.URL}

	// Act
	go func() { code <- run(ctx, args, logw); logw.Close() }()

	// Assert
	read := bufio.NewReader(logs)
	line, err := read.ReadString('\n')
	require.NoError(t, err)
	addr := regexp.MustCompile(`level=INFO msg=listening addr=(127\.0\.0\.1:\d+)\n$`).FindStringSubmatch(line)
	require.Len(t, addr, 2, "the first log line names no address: %q", line)
	status, body := subscribe(t, addr[1])
	assert.Equal(t, http.StatusCreated, status)
	assert.JSONEq(t, `{"id":"the-go-blog","name":"The Go Blog","topic":"go-programming","unread_count":1}`, body)
	saved, err := os.ReadFile(filepath.Join(data, "feeds.json"))
	require.NoError(t, err)
	assert.JSONEq(t, `[{"id":"the-go-blog","name":"The Go Blog","topic":"go-programming"}]`, string(saved))
	cancel()
	rest, err := io.ReadAll(read)
	require.NoError(t, err)
	assert.Empty(t, string(rest))
	assert.Equal(t, 0, <-code)
}
