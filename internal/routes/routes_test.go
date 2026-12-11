package routes_test

import (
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
)

const site = "http://127.0.0.1:4321"

// mockFeeds stands in for the feeds you follow.
type mockFeeds struct{ mock.Mock }

func (m *mockFeeds) Feeds() []store.Feed {
	feeds, _ := m.Called().Get(0).([]store.Feed)
	return feeds
}

// call asks the routes for GET /api/feeds, in memory, with the Origin header (none when empty), when you follow feeds,
// and returns the answer and its body.
func call(t *testing.T, feeds []store.Feed, origin string) (*http.Response, string) {
	t.Helper()
	followed := &mockFeeds{}
	followed.On("Feeds").Return(feeds)
	req := httptest.NewRequest(http.MethodGet, "/api/feeds", nil)
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	res, err := routes.New(followed, site).Test(req)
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
