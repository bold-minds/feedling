// Package routes answers the web app: each call to the Feedling program's API.
package routes

import (
	"context"
	"errors"
	"fmt"
	"net"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"

	"github.com/bold-minds/feedling/internal/store"
	"github.com/bold-minds/feedling/internal/subscriptions"
)

// feedLister is what the routes ask to know your feeds and the topics, and to add a feed.
type feedLister interface {
	Feeds() []store.Feed
	Topics() []subscriptions.Topic
	AddFeed(ctx context.Context, id string) (store.Feed, int, error)
}

// New returns the app answering each call; only a page from site may read the answers.
func New(subs feedLister, site string) *fiber.App {
	app := fiber.New()
	app.Use(cors.New(cors.Config{AllowOrigins: []string{site}}))
	app.Get("/api/feeds", listFeeds(subs))
	app.Post("/api/feeds", addFeed(subs))
	app.Get("/api/topics", listTopics(subs))
	return app
}

// Serve answers the web app's calls on ln until ctx is done, then stops.
func Serve(ctx context.Context, ln net.Listener, subs feedLister, site string) error {
	cfg := fiber.ListenConfig{GracefulContext: ctx, DisableStartupMessage: true}
	//nolint:contextcheck // a call's context is its request's; Serve's ctx stops the program
	if err := New(subs, site).Listener(ln, cfg); err != nil {
		return fmt.Errorf("answer the web app: %w", err)
	}
	return nil
}

// listFeeds answers GET /api/feeds: your feeds and the unread total. Items are kept, but nothing counts the
// unread ones yet, so every count is 0.
func listFeeds(subs feedLister) fiber.Handler {
	return func(c fiber.Ctx) error {
		feeds := []feedAnswer{}
		for _, f := range subs.Feeds() {
			feeds = append(feeds, feedAnswer{ID: f.ID, Name: f.Name, Topic: f.Topic})
		}
		return c.JSON(fiber.Map{"feeds": feeds, "unread_total": 0})
	}
}

// addFeed answers POST /api/feeds: it follows the topics' feed the call names, and answers with the feed and the
// number of items it brought, all unread.
func addFeed(subs feedLister) fiber.Handler {
	return func(c fiber.Ctx) error {
		var call struct {
			Feed string `json:"feed"`
		}
		if c.Bind().JSON(&call) != nil || call.Feed == "" {
			return fail(c, fiber.StatusUnprocessableEntity, "invalid", "Say which feed to subscribe to.")
		}
		feed, brought, err := subs.AddFeed(c.Context(), call.Feed)
		switch {
		case errors.Is(err, subscriptions.ErrAlreadySubscribed):
			return fail(c, fiber.StatusConflict, "already_subscribed", "You follow that feed already.")
		case errors.Is(err, subscriptions.ErrNotInTopics):
			return fail(c, fiber.StatusUnprocessableEntity, "invalid", "No topic holds that feed.")
		case err != nil:
			return fmt.Errorf("subscribe to %s: %w", call.Feed, err)
		}
		return c.Status(fiber.StatusCreated).JSON(feedAnswer{
			ID: feed.ID, Name: feed.Name, Topic: feed.Topic, UnreadCount: brought,
		})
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
