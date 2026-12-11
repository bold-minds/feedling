//go:build behavior

package behavior_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"testing/fstest"

	"github.com/cucumber/godog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bold-minds/feedling/internal/feedreader"
	"github.com/bold-minds/feedling/internal/store"
	"github.com/bold-minds/feedling/internal/subscriptions"
)

// reading is one Subscribe tap as the Feed reader part of it sees it: the topic's feed, and what reading it gave.
type reading struct {
	feed  subscriptions.TopicFeed
	items []feedreader.Item
	err   error
}

type readingKey struct{}

func feedReaderSteps(sc *godog.ScenarioContext) {
	sc.Step(`^Go programming shows The Go Blog with Subscribe$`, goProgrammingShowsTheGoBlog)
	sc.Step(`^you tap Subscribe$`, youTapSubscribe)
	sc.Step(`^a wait shows "([^"]*)" and "([^"]*)"\.$`, aWaitShows)
}

func goProgrammingShowsTheGoBlog(ctx context.Context) (context.Context, error) {
	feed, err := theGoBlogToSubscribeTo()
	return context.WithValue(ctx, readingKey{}, &reading{feed: feed}), err
}

func youTapSubscribe(ctx context.Context) error {
	r, err := readingOf(ctx)
	if err != nil {
		return err
	}
	// The local copy of the feed sites, which Docker Compose started, answers where the web address would.
	reader := feedreader.New(&http.Client{}, "http://127.0.0.1:"+port("SITES_PORT", "4399"))
	r.items, r.err = reader.Fetch(ctx, r.feed.URL)
	return nil
}

func aWaitShows(ctx context.Context, subscribing, fetching string) error {
	r, err := readingOf(ctx)
	if err != nil {
		return err
	}
	return r.shows(godog.T(ctx), subscribing, fetching)
}

// shows checks the two lines the wait says against the feed it is for, and that its items arrived from its site.
func (r *reading) shows(t godog.TestingT, subscribing, fetching string) error {
	address, err := url.Parse(r.feed.URL)
	require.NoError(t, err)
	assert.Equal(t, "Subscribing to "+r.feed.Name, subscribing)
	assert.Equal(t, "Fetching its items from "+address.Hostname(), fetching)
	require.NoError(t, r.err, "reading %s", r.feed.URL)
	require.NotEmpty(t, r.items, "no items came from %s", r.feed.URL)
	for _, item := range r.items {
		assert.NotEmpty(t, item.Title)
		assert.NotEmpty(t, item.Link)
		assert.False(t, item.Time.IsZero(), "%q has no time", item.Title)
	}
	return nil
}

// theGoBlogToSubscribeTo finds The Go Blog among the feeds Go programming shows, with none followed yet.
func theGoBlogToSubscribeTo() (subscriptions.TopicFeed, error) {
	nothingFollowed, err := store.Open(fstest.MapFS{})
	if err != nil {
		return subscriptions.TopicFeed{}, fmt.Errorf("open an empty store: %w", err)
	}
	for _, topic := range subscriptions.New(nothingFollowed).Topics() {
		for _, feed := range topic.Feeds {
			if topic.ID == "go-programming" && feed.ID == "the-go-blog" && !feed.Subscribed {
				return feed, nil
			}
		}
	}
	return subscriptions.TopicFeed{}, errors.New("Go programming doesn't show The Go Blog with Subscribe")
}

func readingOf(ctx context.Context) (*reading, error) {
	r, ok := ctx.Value(readingKey{}).(*reading)
	if !ok {
		return nil, errors.New("no feed was chosen to subscribe to")
	}
	return r, nil
}

// port is the port number the environment names, or the one compose.yaml publishes by default.
func port(name, fallback string) string {
	if p := os.Getenv(name); p != "" {
		return p
	}
	return fallback
}
