// Command feedling gives your browser the web app, at an address only this computer opens.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"

	"feedling/internal/routes"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "feedling:", err)
		stop()
		os.Exit(1) //nolint:gocritic // stop is called first, no other defer is waiting
	}
}

func run(ctx context.Context, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("feedling", flag.ContinueOnError)
	addr := flags.String("addr", "127.0.0.1:8080", "the address to open, on this computer")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("read the options: %w", err)
	}
	pages, err := routes.Pages()
	if err != nil {
		return fmt.Errorf("find the web app: %w", err)
	}
	l, err := new(net.ListenConfig).Listen(ctx, "tcp", *addr)
	if err != nil {
		return fmt.Errorf("open %s: %w", *addr, err)
	}
	fmt.Fprintf(out, "Feedling is open at http://%s\n", l.Addr())
	if err = routes.Serve(ctx, l, routes.Handler(pages)); err != nil {
		return fmt.Errorf("give the web app at %s: %w", l.Addr(), err)
	}
	return nil
}
