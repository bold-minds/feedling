package routes_test

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/bold-minds/feedling/internal/routes"
	"github.com/bold-minds/feedling/internal/store"
	"github.com/bold-minds/feedling/internal/subscriptions"
)

const site = "http://127.0.0.1:4321"

// mockFeeds stands in for the feeds you follow and the topics.
type mockFeeds struct{ mock.Mock }

func (m *mockFeeds) Feeds() []store.Feed {
	feeds, _ := m.Called().Get(0).([]store.Feed)
	return feeds
}

func (m *mockFeeds) Topics() []subscriptions.Topic {
	topics, _ := m.Called().Get(0).([]subscriptions.Topic)
	return topics
}

// aContext matches the context of the call the routes answer: a live one, ended by neither side yet.
var aContext = mock.MatchedBy(func(ctx context.Context) bool { return ctx != nil && ctx.Err() == nil })

func (m *mockFeeds) AddFeed(ctx context.Context, id string) (store.Feed, int, error) {
	args := m.Called(ctx, id)
	feed, _ := args.Get(0).(store.Feed)
	return feed, args.Int(1), args.Error(2)
}

// call asks the routes for GET /api/feeds, in memory, with the Origin header (none when empty), when you follow feeds,
// and returns the answer and its body.
func call(t *testing.T, feeds []store.Feed, origin string) (*http.Response, string) {
	t.Helper()
	followed := &mockFeeds{}
	followed.On("Feeds").Return(feeds)
	return get(t, followed, "/api/feeds", origin)
}

// get asks the routes for path, in memory, with the Origin header (none when empty); it returns the answer and body.
func get(t *testing.T, subs *mockFeeds, path, origin string) (*http.Response, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	res, err := routes.New(subs, site).Test(req)
	require.NoError(t, err)
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return res, string(body)
}

// mockListener is a listener whose Accept the test sets; the rest is a real listener's.
type mockListener struct {
	net.Listener
	mock.Mock
}

func (m *mockListener) Accept() (net.Conn, error) { return nil, m.Called().Error(0) }

func TestServeReturnsAnErrorWhenItCannotAccept(t *testing.T) {
	inner, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	ln := &mockListener{Listener: inner}
	ln.On("Accept").Return(errors.New("accept broke"))
	assert.Error(t, routes.Serve(t.Context(), ln, &mockFeeds{}, site))
}

func TestFeedsAnswersTheSiteWithNoFeedsYet(t *testing.T) {
	res, body := call(t, []store.Feed{}, site)
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.JSONEq(t, `{"feeds":[],"unread_total":0}`, body)
}

func TestABrowserCallFromTheSiteMayReadTheAnswer(t *testing.T) {
	res, _ := call(t, []store.Feed{}, site)
	assert.Equal(t, site, res.Header.Get("Access-Control-Allow-Origin"))
}

func TestFeedsAnswersWithYourFeedsAndTheirUnreadCounts(t *testing.T) {
	_, body := call(t, []store.Feed{{ID: "orbit", Name: "Orbit", Topic: "sky"}}, site)
	assert.JSONEq(t, `{"feeds":[{"id":"orbit","name":"Orbit","topic":"sky","unread_count":0}],"unread_total":0}`, body)
}

func TestABrowserCallFromAnotherAddressMayNotReadTheAnswer(t *testing.T) {
	res, _ := call(t, []store.Feed{}, "http://other.example")
	assert.Equal(t, http.StatusOK, res.StatusCode) // the browser, not the program, keeps the page from reading it
	assert.Empty(t, res.Header.Get("Access-Control-Allow-Origin"))
}

func TestTopicsAnswersWithEachTopicAndWhetherYouHaveEachFeed(t *testing.T) {
	topics := &mockFeeds{}
	topics.On("Topics").Return([]subscriptions.Topic{{
		ID: "go-programming", Name: "Go programming", Feeds: []subscriptions.TopicFeed{
			{ID: "the-go-blog", Name: "The Go Blog", About: "Official Go team blog.", URL: "https://b.example"},
			{ID: "go-weekly", Name: "Go Weekly", About: "A weekly list of Go links.", URL: "https://s.example",
				Subscribed: true},
		},
	}})
	res, body := get(t, topics, "/api/topics", site)
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.JSONEq(t, `{"topics":[{"id":"go-programming","name":"Go programming","feeds":[
		{"id":"the-go-blog","name":"The Go Blog","about":"Official Go team blog.","subscribed":false},
		{"id":"go-weekly","name":"Go Weekly","about":"A weekly list of Go links.","subscribed":true}]}]}`, body)
}

func TestTopicsAnswersWithAnEmptyListWhenThereAreNone(t *testing.T) {
	topics := &mockFeeds{}
	topics.On("Topics").Return([]subscriptions.Topic{})
	_, body := get(t, topics, "/api/topics", site)
	assert.JSONEq(t, `{"topics":[]}`, body)
}
