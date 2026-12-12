// Command feedling is the Feedling program: it answers the Feedling site's calls at its own address.
package main

import (
	"context"
	"flag"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/bold-minds/feedling/internal/feedreader"
	"github.com/bold-minds/feedling/internal/routes"
	"github.com/bold-minds/feedling/internal/store"
	"github.com/bold-minds/feedling/internal/subscriptions"
)

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stderr))
}

// run answers at the address its flags give until ctx is done or the program is told to stop, logging to logs; it
// returns the exit code: 0 once stopped, 1 when it can't answer, 2 for flags it doesn't take.
func run(ctx context.Context, args []string, logs io.Writer) int {
	log := slog.New(slog.NewTextHandler(logs, nil))
	flags := flag.NewFlagSet("feedling", flag.ContinueOnError)
	flags.SetOutput(logs)
	addr := flags.String("addr", "127.0.0.1:4380", "the address the Feedling program answers at")
	data := flags.String("data", ".", "the folder holding the data files")
	site := flags.String("site", "http://127.0.0.1:4321", "the site's address, the only page that may read answers")
	sites := flags.String("feed-sites", os.Getenv("FEED_SITES"), "the feed sites' address, FEED_SITES when not given")
	if flags.Parse(args) != nil {
		return 2
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	files, err := store.Open(os.DirFS(*data), store.Dir(*data))
	var ln net.Listener
	if err == nil {
		ln, err = (&net.ListenConfig{}).Listen(ctx, "tcp", *addr)
	}
	if err == nil {
		log.Info("listening", "addr", ln.Addr().String())
		err = routes.Serve(ctx, ln, subscriptions.New(files, feedreader.New(*sites)), *site)
	}
	if err != nil {
		log.Error("feedling stopped", "error", err)
		return 1
	}
	return 0
}
