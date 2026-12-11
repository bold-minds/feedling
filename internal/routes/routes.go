// Package routes answers the web app: each call to the Feedling program's API.
package routes

import (
	"context"
	"fmt"
	"net"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"

	"github.com/bold-minds/feedling/internal/store"
	"github.com/bold-minds/feedling/internal/subscriptions"
)

// feedLister is what the routes ask to know your feeds and the topics.
type feedLister interface {
	Feeds() []store.Feed
	Topics() []subscriptions.Topic
}

// New returns the app answering each call; only a page from site may read the answers.
func New(subs feedLister, site string) *fiber.App {
	app := fiber.New()
	app.Use(cors.New(cors.Config{AllowOrigins: []string{site}}))
	app.Get("/api/feeds", listFeeds(subs))
	app.Get("/api/topics", listTopics(subs))
	return app
}

// Serve answers the web app's calls on ln until ctx is done, then stops.
func Serve(ctx context.Context, ln net.Listener, subs feedLister, site string) error {
	cfg := fiber.ListenConfig{GracefulContext: ctx, DisableStartupMessage: true}
	if err := New(subs, site).Listener(ln, cfg); err != nil {
		return fmt.Errorf("answer the web app: %w", err)
	}
	return nil
}

// listFeeds answers GET /api/feeds: your feeds and the unread total. No items are kept yet, so every count is 0.
func listFeeds(subs feedLister) fiber.Handler {
	return func(c fiber.Ctx) error {
		feeds := []feedAnswer{}
		for _, f := range subs.Feeds() {
			feeds = append(feeds, feedAnswer{ID: f.ID, Name: f.Name, Topic: f.Topic})
		}
		return c.JSON(fiber.Map{"feeds": feeds, "unread_total": 0})
	}
}

// listTopics answers GET /api/topics: the topics that come with the app and whether you have each feed.
func listTopics(subs feedLister) fiber.Handler {
	return func(c fiber.Ctx) error {
		topics := subs.Topics()
		if topics == nil {
			topics = []subscriptions.Topic{}
		}
		return c.JSON(fiber.Map{"topics": topics})
	}
}
