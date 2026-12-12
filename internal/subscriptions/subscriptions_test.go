package subscriptions_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/bold-minds/feedling/internal/feedreader"
	"github.com/bold-minds/feedling/internal/store"
	"github.com/bold-minds/feedling/internal/subscriptions"
)

// mockFiles stands in for what the data files held.
type mockFiles struct{ mock.Mock }

func (m *mockFiles) Feeds() []store.Feed {
	feeds, _ := m.Called().Get(0).([]store.Feed)
	return feeds
}

func (m *mockFiles) Items() []store.Item {
	items, _ := m.Called().Get(0).([]store.Item)
	return items
}

func (m *mockFiles) SaveFeeds(feeds []store.Feed) error {
	return m.Called(feeds).Error(0)
}

func (m *mockFiles) SaveItems(items []store.Item) error {
	return m.Called(items).Error(0)
}

// mockFetcher stands in for the Feed reader.
type mockFetcher struct{ mock.Mock }

func (m *mockFetcher) Fetch(ctx context.Context, address string) ([]feedreader.Item, error) {
	args := m.Called(ctx, address)
	items, _ := args.Get(0).([]feedreader.Item)
	return items, args.Error(1)
}

// topicsFor returns the topics when you follow the feeds given.
func topicsFor(followed ...store.Feed) []subscriptions.Topic {
	files := &mockFiles{}
	files.On("Feeds").Return(followed)
	return subscriptions.New(files, &mockFetcher{}).Topics()
}

func Test_List_Feeds_Succeeds(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		held []store.Feed
	}{
		{
			name: "the feeds the files held",
			held: []store.Feed{{ID: "orbit-notes", Name: "Orbit Notes", Topic: "sky-and-space"}},
		},
		{name: "no feeds yet", held: []store.Feed{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			files := &mockFiles{}
			files.On("Feeds").Return(tc.held)
			list := subscriptions.New(files, &mockFetcher{})

			// Act
			got := list.Feeds()

			// Assert
			assert.Equal(t, tc.held, got)
			files.AssertExpectations(t)
		})
	}
}

func TestTopicsComeWithTheAppWithTheirFeedCounts(t *testing.T) {
	counts := map[string]int{}
	var names []string
	for _, topic := range topicsFor() {
		names = append(names, topic.Name)
		counts[topic.Name] = len(topic.Feeds)
	}
	assert.Equal(t, []string{
		"Go programming", "AI & agents", "Software architecture", "Startups & SaaS",
		"Web performance & front-end", "Homelab & self-hosting", "Personal finance", "Motorcycles",
		"Drums & music", "Mind & mental health", "Fitness", "Retro gaming & VR",
	}, names)
	assert.Equal(t, map[string]int{
		"Go programming": 19, "AI & agents": 42, "Software architecture": 50, "Startups & SaaS": 40,
		"Web performance & front-end": 44, "Homelab & self-hosting": 26, "Personal finance": 43, "Motorcycles": 33,
		"Drums & music": 29, "Mind & mental health": 34, "Fitness": 26, "Retro gaming & VR": 32,
	}, counts)
}

func TestEachTopicFeedHasAnIDNameOneLineAndWebAddress(t *testing.T) {
	topics := topicsFor()
	require.Equal(t, "go-programming", topics[0].ID)
	assert.Equal(t, subscriptions.TopicFeed{
		ID:    "the-go-blog",
		Name:  "The Go Blog",
		About: "Official Go team blog",
		URL:   "https://go.dev/blog/feed.atom",
	}, topics[0].Feeds[0])
	assert.Equal(t, "Go Weekly", topics[0].Feeds[1].Name)
	assert.Equal(t, "https://golangweekly.com/rss/", topics[0].Feeds[1].URL)
}

func TestEveryTopicFeedHasANameOneLineAndWebAddress(t *testing.T) {
	total := 0
	seen := map[string]bool{}
	for _, topic := range topicsFor() {
		for _, feed := range topic.Feeds {
			total++
			assert.False(t, seen[feed.ID], "%s is twice in the file, again in %s", feed.ID, topic.Name)
			seen[feed.ID] = true
			assert.NotEmpty(t, feed.Name)
			assert.NotEmpty(t, feed.About)
			assert.True(t, strings.HasPrefix(feed.URL, "http"), feed.URL)
		}
	}
	assert.Equal(t, 418, total)
}

func TestATopicFeedYouFollowIsSubscribed(t *testing.T) {
	var subscribed []string
	for _, topic := range topicsFor(store.Feed{ID: "the-go-blog", Name: "The Go Blog", Topic: "go-programming"}) {
		for _, feed := range topic.Feeds {
			if feed.Subscribed {
				subscribed = append(subscribed, feed.ID)
			}
		}
	}
	assert.Equal(t, []string{"the-go-blog"}, subscribed)
}
