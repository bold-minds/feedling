package routes_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"

	"github.com/bold-minds/feedling/internal/routes"
)

func TestServeAnswersUntilItsContextIsDone(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	served := make(chan error, 1)
	go func() { served <- routes.Serve(ctx, ln) }()

	res, err := http.Get("http://" + ln.Addr().String() + "/")
	if err != nil {
		t.Fatalf("the program didn't answer: %v", err)
	}
	res.Body.Close()

	cancel()
	if got := <-served; got != nil {
		t.Fatalf("Serve stopped with %v, want nil once its context is done", got)
	}
}

// brokenListener is a listener that can't accept a call.
type brokenListener struct{ net.Listener }

func (brokenListener) Accept() (net.Conn, error) { return nil, errors.New("accept broke") }

func TestServeReturnsAnErrorWhenItCannotAccept(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	if routes.Serve(t.Context(), brokenListener{ln}) == nil {
		t.Fatal("Serve returned nil, want the error accepting a call")
	}
}
