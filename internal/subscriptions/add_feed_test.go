package subscriptions_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/bold-minds/feedling/internal/feedreader"
	"github.com/bold-minds/feedling/internal/store"
	"github.com/bold-minds/feedling/internal/subscriptions"
)

const goBlogAddress = "https://go.dev/blog/feed.atom"

// callKey keys what addCall carries, so a Fetch given another context doesn't match.
type callKey struct{}

// addCall is the context of a call to add a feed.
var addCall = context.WithValue(context.Background(), callKey{}, "add")

var (
	goBlog   = store.Feed{ID: "the-go-blog", Name: "The Go Blog", Topic: "go-programming"}
	daveFeed = store.Feed{ID: "dave-cheney", Name: "Dave Cheney", Topic: "go-programming"}
	daveItem = store.Item{Feed: "dave-cheney", Title: "Errors are values", Link: "https://dave.cheney.net/errors"}
	fetched  = []feedreader.Item{
		{
			Title: "Testing time", Summary: "Without waiting.", Link: "https://go.dev/blog/testing-time",
			Time: time.Date(2026, 6, 18, 16, 0, 0, 0, time.UTC),
		},
		{Title: "Go 1.25", Link: "https://go.dev/blog/go1.25", Time: time.Date(2026, 8, 12, 16, 0, 0, 0, time.UTC)},
	}
	brought = []store.Item{
		{
			Feed: "the-go-blog", Title: "Testing time", Summary: "Without waiting.", Link: "https://go.dev/blog/testing-time",
			Time: time.Date(2026, 6, 18, 16, 0, 0, 0, time.UTC),
		},
		{
			Feed: "the-go-blog", Title: "Go 1.25", Link: "https://go.dev/blog/go1.25",
			Time: time.Date(2026, 8, 12, 16, 0, 0, 0, time.UTC),
		},
	}
)

// followed returns files holding the feeds and items given.
func followed(feeds []store.Feed, items []store.Item) *mockFiles {
	files := &mockFiles{}
	files.On("Feeds").Return(feeds)
	files.On("Items").Return(items)
	return files
}

func Test_List_AddFeed_Succeeds(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		feeds     []store.Feed
		items     []store.Item
		wantFeeds []store.Feed
		wantItems []store.Item
	}{
		{
			name: "a first feed", feeds: []store.Feed{}, items: []store.Item{},
			wantFeeds: []store.Feed{goBlog}, wantItems: brought,
		},
		{
			name: "a feed beside one you follow", feeds: []store.Feed{daveFeed}, items: []store.Item{daveItem},
			wantFeeds: []store.Feed{daveFeed, goBlog}, wantItems: append([]store.Item{daveItem}, brought...),
		},
		{
			name: "a feed whose items an earlier add left", feeds: []store.Feed{daveFeed},
			items: []store.Item{
				daveItem, {Feed: "the-go-blog", Title: "Go 1.25", Link: "https://go.dev/blog/go1.25", Read: true},
			},
			wantFeeds: []store.Feed{daveFeed, goBlog}, wantItems: append([]store.Item{daveItem}, brought...),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			kept := slices.Clone(tc.items)
			files := followed(tc.feeds, tc.items)
			files.On("SaveItems", tc.wantItems).Return(nil).Once()
			files.On("SaveFeeds", tc.wantFeeds).Return(nil).Once()
			fetch := &mockFetcher{}
			fetch.On("Fetch", addCall, goBlogAddress).Return(fetched, nil).Once()
			list := subscriptions.New(files, fetch)

			// Act
			feed, count, err := list.AddFeed(addCall, "the-go-blog")

			// Assert
			require.NoError(t, err)
			assert.Equal(t, goBlog, feed)
			assert.Equal(t, 2, count)
			assert.Equal(t, kept, tc.items, "the items it was given are left as they were")
			files.AssertExpectations(t)
			fetch.AssertExpectations(t)
		})
	}
}

func Test_List_AddFeed_Fails(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		id    string
		feeds []store.Feed
		want  error
	}{
		{name: "a feed no topic holds", id: "orbit-notes", feeds: []store.Feed{}, want: subscriptions.ErrNotInTopics},
		{
			name: "a feed you follow already", id: "dave-cheney", feeds: []store.Feed{daveFeed},
			want: subscriptions.ErrAlreadySubscribed,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			files := &mockFiles{}
			files.On("Feeds").Return(tc.feeds).Maybe()
			files.On("Items").Return([]store.Item{}).Maybe()
			fetch := &mockFetcher{}
			list := subscriptions.New(files, fetch)

			// Act
			feed, count, err := list.AddFeed(addCall, tc.id)

			// Assert
			require.ErrorIs(t, err, tc.want)
			assert.Equal(t, store.Feed{}, feed)
			assert.Zero(t, count)
			files.AssertExpectations(t)
			fetch.AssertExpectations(t)
		})
	}
}

func Test_List_AddFeed_WithASiteThatFails_Fails(t *testing.T) {
	t.Parallel()

	// Arrange
	files := &mockFiles{}
	files.On("Feeds").Return([]store.Feed{})
	fetch := &mockFetcher{}
	fetch.On("Fetch", addCall, goBlogAddress).Return(nil, errors.New("the site answered 404")).Once()
	list := subscriptions.New(files, fetch)

	// Act
	feed, count, err := list.AddFeed(addCall, "the-go-blog")

	// Assert
	require.EqualError(t, err, "add feed the-go-blog: the site answered 404")
	assert.Equal(t, store.Feed{}, feed)
	assert.Zero(t, count)
	files.AssertExpectations(t)
	fetch.AssertExpectations(t)
}

func Test_List_AddFeed_WithItemsNotSaved_Fails(t *testing.T) {
	t.Parallel()

	// Arrange
	files := followed([]store.Feed{}, []store.Item{})
	files.On("SaveItems", brought).Return(errors.New("disk full")).Once()
	fetch := &mockFetcher{}
	fetch.On("Fetch", addCall, goBlogAddress).Return(fetched, nil).Once()
	list := subscriptions.New(files, fetch)

	// Act
	feed, count, err := list.AddFeed(addCall, "the-go-blog")

	// Assert
	require.EqualError(t, err, "add feed the-go-blog: disk full")
	assert.Equal(t, store.Feed{}, feed)
	assert.Zero(t, count)
	files.AssertExpectations(t)
	files.AssertNotCalled(t, "SaveFeeds", mock.Anything)
	fetch.AssertExpectations(t)
}

func Test_List_AddFeed_WithFeedsNotSaved_Fails(t *testing.T) {
	t.Parallel()

	// Arrange
	files := followed([]store.Feed{daveFeed}, []store.Item{daveItem})
	files.On("SaveItems", append([]store.Item{daveItem}, brought...)).Return(nil).Once()
	files.On("SaveFeeds", []store.Feed{daveFeed, goBlog}).Return(errors.New("disk full")).Once()
	files.On("SaveItems", []store.Item{daveItem}).Return(nil).Once()
	fetch := &mockFetcher{}
	fetch.On("Fetch", addCall, goBlogAddress).Return(fetched, nil).Once()
	list := subscriptions.New(files, fetch)

	// Act
	feed, count, err := list.AddFeed(addCall, "the-go-blog")

	// Assert
	require.EqualError(t, err, "add feed the-go-blog: disk full")
	assert.Equal(t, store.Feed{}, feed)
	assert.Zero(t, count)
	files.AssertExpectations(t)
	fetch.AssertExpectations(t)
}

func Test_List_AddFeed_WithFilesSavedDuringTheFetch_Succeeds(t *testing.T) {
	t.Parallel()

	// Arrange
	// Nothing is read before the fetch but the feeds, to see the feed isn't followed yet; what is saved while the
	// site answers is there to read once it has.
	files := &mockFiles{}
	files.On("Feeds").Return([]store.Feed{}).Once()
	files.On("SaveItems", append([]store.Item{daveItem}, brought...)).Return(nil).Once()
	files.On("SaveFeeds", []store.Feed{daveFeed, goBlog}).Return(nil).Once()
	fetch := &mockFetcher{}
	fetch.On("Fetch", addCall, goBlogAddress).Run(func(mock.Arguments) {
		files.On("Feeds").Return([]store.Feed{daveFeed})
		files.On("Items").Return([]store.Item{daveItem})
	}).Return(fetched, nil).Once()
	list := subscriptions.New(files, fetch)

	// Act
	feed, count, err := list.AddFeed(addCall, "the-go-blog")

	// Assert
	require.NoError(t, err)
	assert.Equal(t, goBlog, feed)
	assert.Equal(t, 2, count)
	files.AssertExpectations(t)
	fetch.AssertExpectations(t)
}
