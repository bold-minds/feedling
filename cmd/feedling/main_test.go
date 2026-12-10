// A main package's tests sit inside it: run is not exported, and nothing can import a main package.
package main

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"regexp"
	"testing"
)

func TestRunAnswersAtItsAddressUntilItsContextIsDone(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	logs, logw := io.Pipe()
	code := make(chan int, 1)
	go func() { code <- run(ctx, []string{"-addr", "127.0.0.1:0"}, logw) }()

	line, err := bufio.NewReader(logs).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	go io.Copy(io.Discard, logs)
	addr := regexp.MustCompile(`addr=(\S+)`).FindStringSubmatch(line)
	if addr == nil {
		t.Fatalf("the first log line names no address: %q", line)
	}
	res, err := http.Get("http://" + addr[1] + "/")
	if err != nil {
		t.Fatalf("the program didn't answer at %s: %v", addr[1], err)
	}
	res.Body.Close()

	cancel()
	if got := <-code; got != 0 {
		t.Fatalf("run returned %d, want 0 once its context is done", got)
	}
}

func TestRunFailsWhenItsAddressIsTaken(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	if got := run(t.Context(), []string{"-addr", ln.Addr().String()}, io.Discard); got != 1 {
		t.Fatalf("run returned %d, want 1", got)
	}
}

func TestRunRefusesAFlagItDoesNotKnow(t *testing.T) {
	if got := run(t.Context(), []string{"-nope"}, io.Discard); got != 2 {
		t.Fatalf("run returned %d, want 2", got)
	}
}
