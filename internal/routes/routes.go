// Package routes answers the web app: its page files, served from the folder built into the program.
package routes

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"time"
)

// The built web app; the folder holds only a placeholder until `task install` builds the page into it.
//
//go:embed all:dist
var built embed.FS

const (
	headerWait   = 5 * time.Second
	shutdownWait = 5 * time.Second
)

// Pages is the built web app's files.
func Pages() (fs.FS, error) {
	pages, err := fs.Sub(built, "dist")
	if err != nil {
		return nil, fmt.Errorf("open the built web app: %w", err)
	}
	return pages, nil
}

// Handler gives each file of pages at its path, and index.html at the root.
func Handler(pages fs.FS) http.Handler {
	return http.FileServerFS(pages)
}

// Serve answers on l until ctx ends, then lets requests in flight finish.
func Serve(ctx context.Context, l net.Listener, h http.Handler) error {
	srv := &http.Server{Handler: h, ReadHeaderTimeout: headerWait}
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(l) }()

	select {
	case err := <-failed:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}
	stop, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownWait)
	defer cancel()
	if err := srv.Shutdown(stop); err != nil {
		return fmt.Errorf("shut down: %w", err)
	}
	if err := <-failed; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}
