// Package subscriptions knows your feeds.
package subscriptions

import "github.com/bold-minds/feedling/internal/store"

// savedFeeds is the one call List makes on what the data files held.
type savedFeeds interface {
	Feeds() []store.Feed
}

// List answers which feeds you follow, from what the data files held.
type List struct {
	saved savedFeeds
}

// New returns a List answering from saved.
func New(saved savedFeeds) *List {
	return &List{saved: saved}
}

// Feeds returns the feeds you follow.
func (l *List) Feeds() []store.Feed {
	return l.saved.Feeds()
}
