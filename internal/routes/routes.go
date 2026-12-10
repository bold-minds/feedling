// Package routes answers the web app: each call to the Feedling program's API.
package routes

import (
	"context"
	"fmt"
	"net"

	"github.com/gofiber/fiber/v3"
)

// Serve answers the web app's calls on ln until ctx is done, then stops.
func Serve(ctx context.Context, ln net.Listener) error {
	cfg := fiber.ListenConfig{GracefulContext: ctx, DisableStartupMessage: true}
	if err := fiber.New().Listener(ln, cfg); err != nil {
		return fmt.Errorf("answer the web app: %w", err)
	}
	return nil
}
