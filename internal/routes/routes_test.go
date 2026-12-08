package routes_test

import (
	"context"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"feedling/internal/routes"
)

func get(t *testing.T, url string) (int, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	var body strings.Builder
	buf := make([]byte, 512)
	for {
		n, readErr := res.Body.Read(buf)
		body.Write(buf[:n])
		if readErr != nil {
			break
		}
	}
	return res.StatusCode, body.String()
}

func TestHandlerGivesThePageAtTheRoot(t *testing.T) {
	pages := fstest.MapFS{"index.html": {Data: []byte("<h1>Feedling</h1>")}}
	srv := httptest.NewServer(routes.Handler(pages))
	t.Cleanup(srv.Close)

	status, body := get(t, srv.URL+"/")

	if status != http.StatusOK || body != "<h1>Feedling</h1>" {
		t.Fatalf("got %d %q, want 200 and the page", status, body)
	}
}

func TestHandlerAnswersNotFoundForAFileItLacks(t *testing.T) {
	srv := httptest.NewServer(routes.Handler(fstest.MapFS{}))
	t.Cleanup(srv.Close)

	status, _ := get(t, srv.URL+"/missing.js")

	if status != http.StatusNotFound {
		t.Fatalf("got %d, want 404", status)
	}
}

func TestPagesHoldsTheBuiltPageFolder(t *testing.T) {
	pages, err := routes.Pages()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = fs.ReadDir(pages, "."); err != nil {
		t.Fatalf("the embedded pages can't be listed: %v", err)
	}
}

func TestServeAnswersUntilItsContextEnds(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- routes.Serve(ctx, l, routes.Handler(fstest.MapFS{"index.html": {Data: []byte("ok")}})) }()

	status, _ := get(t, "http://"+l.Addr().String()+"/")
	cancel()

	if status != http.StatusOK {
		t.Fatalf("got %d, want 200", status)
	}
	if serveErr := <-done; serveErr != nil {
		t.Fatalf("Serve returned %v after its context ended, want nil", serveErr)
	}
}

func TestServeReturnsAnErrorWhenItCannotListen(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_ = l.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()

	if serveErr := routes.Serve(ctx, l, routes.Handler(fstest.MapFS{})); serveErr == nil {
		t.Fatal("Serve returned nil on a closed listener, want an error")
	}
}
