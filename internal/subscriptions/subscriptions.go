// Package subscriptions knows the topics and your feeds, and adds the feeds you pick.
package subscriptions

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/bold-minds/feedling/internal/feedreader"
	"github.com/bold-minds/feedling/internal/store"
)

// ErrNotInTopics is what AddFeed gives for a feed id no topic holds.
var ErrNotInTopics = errors.New("no topic holds that feed")

// ErrAlreadySubscribed is what AddFeed gives for a feed you follow already.
var ErrAlreadySubscribed = errors.New("you follow that feed already")

// savedFiles is what a List asks of what the data files hold.
type savedFiles interface {
	Feeds() []store.Feed
	Items() []store.Item
	SaveFeeds(feeds []store.Feed) error
	SaveItems(items []store.Item) error
}

// fetcher is the one call AddFeed makes on the Feed reader.
type fetcher interface {
	Fetch(ctx context.Context, address string) ([]feedreader.Item, error)
}

// List answers which feeds you follow, from what the data files hold, and adds the ones you pick.
type List struct {
	saved savedFiles
	fetch fetcher

	adding sync.Mutex // one feed is added at a time
}

// New returns a List answering from saved, fetching each feed it adds with fetch.
func New(saved savedFiles, fetch fetcher) *List {
	return &List{saved: saved, fetch: fetch}
}

// Feeds returns the feeds you follow.
func (l *List) Feeds() []store.Feed {
	return l.saved.Feeds()
}

// Topics returns the topics that come with the app, each feed marked Subscribed when you follow it.
func (l *List) Topics() []Topic {
	followed := map[string]bool{}
	for _, f := range l.saved.Feeds() {
		followed[f.ID] = true
	}
	answer := make([]Topic, 0, len(topics))
	for _, t := range topics {
		feeds := make([]TopicFeed, len(t.Feeds))
		for i, f := range t.Feeds {
			f.Subscribed = followed[f.ID]
			feeds[i] = f
		}
		t.Feeds = feeds
		answer = append(answer, t)
	}
	return answer
}

// AddFeed follows the topics' feed id: it fetches the feed first (ending when ctx does), then saves its items and the
// feed together, taking the items back when the feed can't be saved. It returns the feed and how many items it
// brought.
func (l *List) AddFeed(ctx context.Context, id string) (store.Feed, int, error) {
	l.adding.Lock()
	defer l.adding.Unlock()
	feed, address, ok := topicFeed(id)
	if !ok {
		return store.Feed{}, 0, ErrNotInTopics
	}
	followed := func(feeds []store.Feed) bool {
		return slices.ContainsFunc(feeds, func(f store.Feed) bool { return f.ID == id })
	}
	if followed(l.saved.Feeds()) {
		return store.Feed{}, 0, ErrAlreadySubscribed
	}
	fetched, err := l.fetch.Fetch(ctx, address)
	if err != nil {
		return store.Feed{}, 0, fmt.Errorf("add feed %s: %w", id, err)
	}
	// What is saved while the feed was being fetched is read only now, so saving it again loses none of it.
	feeds, items := l.saved.Feeds(), l.saved.Items()
	brought := make([]store.Item, len(fetched))
	for i, f := range fetched {
		brought[i] = store.Item{Feed: id, Title: f.Title, Summary: f.Summary, Link: f.Link, Time: f.Time}
	}
	// Items kept for this feed already, left by an add that failed, are left out, so none is kept twice.
	others := slices.DeleteFunc(slices.Clone(items), func(i store.Item) bool { return i.Feed == id })
	if err = l.saved.SaveItems(slices.Concat(others, brought)); err != nil {
		return store.Feed{}, 0, fmt.Errorf("add feed %s: %w", id, err)
	}
	if err = l.saved.SaveFeeds(slices.Concat(feeds, []store.Feed{feed})); err != nil {
		return store.Feed{}, 0, fmt.Errorf("add feed %s: %w", id, errors.Join(err, l.saved.SaveItems(items)))
	}
	return feed, len(brought), nil
}

// topicFeed finds the topics' feed id: the feed as you would follow it, and its web address.
func topicFeed(id string) (store.Feed, string, bool) {
	for _, t := range topics {
		for _, f := range t.Feeds {
			if f.ID == id {
				return store.Feed{ID: f.ID, Name: f.Name, Topic: t.ID}, f.URL, true
			}
		}
	}
	return store.Feed{}, "", false
}
