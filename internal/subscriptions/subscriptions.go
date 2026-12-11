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
