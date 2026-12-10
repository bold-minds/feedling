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

	"github.com/bold-minds/feedling/internal/routes"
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
	if flags.Parse(args) != nil {
		return 2
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", *addr)
	if err == nil {
		log.Info("listening", "addr", ln.Addr().String())
		err = routes.Serve(ctx, ln)
	}
	if err != nil {
		log.Error("feedling stopped", "error", err)
		return 1
	}
	return 0
}
