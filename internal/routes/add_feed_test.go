package routes_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bold-minds/feedling/internal/routes"
	"github.com/bold-minds/feedling/internal/store"
	"github.com/bold-minds/feedling/internal/subscriptions"
)

// postFeeds is a POST /api/feeds call with body.
func postFeeds(body string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/api/feeds", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

// read returns the whole body of res, closed.
func read(t *testing.T, res *http.Response) string {
	t.Helper()
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return string(body)
}

func Test_addFeed_Succeeds(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		feed    store.Feed
		brought int
		want    string
	}{
		{
			name: "a feed that brought items", feed: store.Feed{ID: "the-go-blog", Name: "The Go Blog", Topic: "go-programming"},
			brought: 3, want: `{"id":"the-go-blog","name":"The Go Blog","topic":"go-programming","unread_count":3}`,
		},
		{
			name: "a feed that brought none", feed: store.Feed{ID: "go-weekly", Name: "Go Weekly", Topic: "go-programming"},
			brought: 0, want: `{"id":"go-weekly","name":"Go Weekly","topic":"go-programming","unread_count":0}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			subs := &mockFeeds{}
			subs.On("AddFeed", aContext, tc.feed.ID).Return(tc.feed, tc.brought, nil).Once()
			app := routes.New(subs, site)

			// Act
			res, err := app.Test(postFeeds(`{"feed":"` + tc.feed.ID + `"}`))

			// Assert
			require.NoError(t, err)
			assert.Equal(t, http.StatusCreated, res.StatusCode)
			assert.JSONEq(t, tc.want, read(t, res))
			subs.AssertExpectations(t)
		})
	}
}

func Test_addFeed_Fails(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		err    error
		status int
		want   string
	}{
		{
			name: "a feed you follow already", err: subscriptions.ErrAlreadySubscribed, status: http.StatusConflict,
			want: `{"error":{"code":"already_subscribed","message":"You follow that feed already."}}`,
		},
		{
			name: "a feed no topic holds", err: subscriptions.ErrNotInTopics, status: http.StatusUnprocessableEntity,
			want: `{"error":{"code":"invalid","message":"No topic holds that feed."}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			subs := &mockFeeds{}
			subs.On("AddFeed", aContext, "orbit-notes").Return(store.Feed{}, 0, tc.err).Once()
			app := routes.New(subs, site)

			// Act
			res, err := app.Test(postFeeds(`{"feed":"orbit-notes"}`))

			// Assert
			require.NoError(t, err)
			assert.Equal(t, tc.status, res.StatusCode)
			assert.JSONEq(t, tc.want, read(t, res))
			subs.AssertExpectations(t)
		})
	}
}

func Test_addFeed_WithAFeedItCannotAdd_Fails(t *testing.T) {
	t.Parallel()

	// Arrange
	subs := &mockFeeds{}
	subs.On("AddFeed", aContext, "the-go-blog").Return(store.Feed{}, 0, errors.New("disk full")).Once()
	app := routes.New(subs, site)

	// Act
	res, err := app.Test(postFeeds(`{"feed":"the-go-blog"}`))

	// Assert
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, res.StatusCode)
	assert.Equal(t, "subscribe to the-go-blog: disk full", read(t, res))
	subs.AssertExpectations(t)
}

func Test_addFeed_WithNoFeedNamed_Fails(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		body string
	}{
		{name: "no feed in the call", body: `{}`},
		{name: "an empty feed", body: `{"feed":""}`},
		{name: "a call that isn't JSON", body: `feed=the-go-blog`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			subs := &mockFeeds{}
			app := routes.New(subs, site)

			// Act
			res, err := app.Test(postFeeds(tc.body))

			// Assert
			require.NoError(t, err)
			assert.Equal(t, http.StatusUnprocessableEntity, res.StatusCode)
			assert.JSONEq(t, `{"error":{"code":"invalid","message":"Say which feed to subscribe to."}}`, read(t, res))
			subs.AssertExpectations(t)
		})
	}
}
