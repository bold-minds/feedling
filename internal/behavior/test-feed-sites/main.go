// Command test-feed-sites is a local copy of the feed sites, for the behavior and end-to-end tests only: Docker Compose
// starts it beside the Feedling program, and nothing the app ships holds it.
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

// handler serves the files of sites by host and path, so a feed at https://go.dev/blog/feed.atom is the file
// go.dev/blog/feed.atom. A file with a sibling named like it plus ".answer" is answered as that sibling says: "slow"
// holds the answer back for slow, "none" gives no answer at all and "cut" cuts the answer off halfway.
func handler(sites fs.FS, slow time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		feed, err := fs.ReadFile(sites, name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		how, err := fs.ReadFile(sites, name+".answer")
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		answer := func(w http.ResponseWriter) { http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(feed)) }
		switch strings.TrimSpace(string(how)) {
		case "":
			answer(w)
		case "slow":
			select {
			case <-time.After(slow):
				answer(w)
			case <-r.Context().Done():
			}
		case "none":
			giveNoAnswer(w)
		case "cut":
			answer(&cutOff{ResponseWriter: w, left: len(feed) / 2})
		default:
			http.Error(w, "no such answer: "+string(how), http.StatusInternalServerError)
		}
	})
}

// cutOff writes only the first left bytes of an answer that says it is longer, and fails on the rest, so the
// connection is closed with the answer unfinished.
type cutOff struct {
	http.ResponseWriter
	left int
}

var errCutOff = errors.New("the answer is cut off")

func (c *cutOff) Write(p []byte) (int, error) {
	n := min(len(p), c.left)
	c.left -= n
	if _, err := c.ResponseWriter.Write(p[:n]); err != nil {
		return 0, fmt.Errorf("write the first part: %w", err)
	}
	if n < len(p) {
		return n, errCutOff
	}
	return n, nil
}

// giveNoAnswer closes the connection without a word.
func giveNoAnswer(w http.ResponseWriter) {
	conn, _, err := http.NewResponseController(w).Hijack()
	if err == nil {
		err = conn.Close()
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stderr))
}

// run serves the feed sites' files until ctx is done or the program is told to stop, logging to logs; it returns the
// exit code: 0 once stopped, 1 when it can't answer, 2 for flags it doesn't take.
func run(ctx context.Context, args []string, logs io.Writer) int {
	log := slog.New(slog.NewTextHandler(logs, nil))
	flags := flag.NewFlagSet("test-feed-sites", flag.ContinueOnError)
	flags.SetOutput(logs)
	addr := flags.String("addr", "127.0.0.1:4390", "the address the feed sites answer at")
	dir := flags.String("dir", ".", "the folder holding a folder of files for each feed site")
	slow := flags.Duration("slow", 3*time.Second, "how long a slow feed holds its answer back")
	if flags.Parse(args) != nil {
		return 2
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", *addr)
	if err == nil {
		log.Info("listening", "addr", ln.Addr().String())
		err = serve(ctx, ln, handler(os.DirFS(*dir), *slow))
	}
	if err != nil {
		log.Error("test-feed-sites stopped", "error", err)
		return 1
	}
	return 0
}

// serve answers at ln with h until ctx is done.
func serve(ctx context.Context, ln net.Listener, h http.Handler) error {
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		if err := srv.Close(); err != nil {
			slog.Warn("closing the feed sites", "error", err)
		}
	}()
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("answer at %s: %w", ln.Addr(), err)
	}
	return nil
}
