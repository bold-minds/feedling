package feedreader_test

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"
	"testing/iotest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/bold-minds/feedling/internal/feedreader"
)

// feedFiles are saved feeds, as their sites sent them.
var feedFiles = fstest.MapFS{
	"orbit.rss": {Data: []byte(`<?xml version="1.0"?>
<rss version="2.0"><channel><title>Orbit Notes</title>
<item><title>Saving bean seed</title><link>https://orbit.example/seed</link>
<description>Leave the best pods on the plant.</description><pubDate>Mon, 08 Dec 2026 05:20:00 -0800</pubDate></item>
<item><title>Second post</title><link>https://orbit.example/two</link>
<description>&lt;p&gt;Hello&lt;/p&gt;&lt;script&gt;alert(1)&lt;/script&gt;</description>
<pubDate>Sun, 07 Dec 2026 05:20:00 -0800</pubDate></item>
</channel></rss>`)},
	"rail.atom": {Data: []byte(`<?xml version="1.0"?>
<feed xmlns="http://www.w3.org/2005/Atom"><title>The Slow Rail</title>
<entry><title>The night train is back</title><link href="https://rail.example/night-train"/>
<summary>From Friday the sleeper leaves at 9:40 pm.</summary><updated>2026-12-08T04:10:00-08:00</updated></entry>
</feed>`)},
}

// mockWeb answers each call of the web with a saved feed.
type mockWeb struct{ mock.Mock }

func (m *mockWeb) Do(req *http.Request) (*http.Response, error) {
	args := m.Called(req)
	res, _ := args.Get(0).(*http.Response)
	return res, args.Error(1)
}

// saved is the web's answer: a 200 holding the saved feed named name.
func saved(t *testing.T, name string) *http.Response {
	t.Helper()
	body, err := feedFiles.Open(name)
	require.NoError(t, err)
	return &http.Response{StatusCode: http.StatusOK, Body: body}
}

func TestFetchReadsAnRSSFeedIntoItems(t *testing.T) {
	web := &mockWeb{}
	web.On("Do", mock.Anything).Return(saved(t, "orbit.rss"), nil)
	items, err := feedreader.New(web, "").Fetch(t.Context(), "https://orbit.example/feed")
	require.NoError(t, err)
	require.Len(t, items, 2)
	assert.Equal(t, "Saving bean seed", items[0].Title)
	assert.Equal(t, "Leave the best pods on the plant.", items[0].Summary)
	assert.Equal(t, "https://orbit.example/seed", items[0].Link)
	assert.True(t, time.Date(2026, 12, 8, 13, 20, 0, 0, time.UTC).Equal(items[0].Time))
}

func TestFetchReadsAnAtomFeedIntoItems(t *testing.T) {
	web := &mockWeb{}
	web.On("Do", mock.Anything).Return(saved(t, "rail.atom"), nil)
	items, err := feedreader.New(web, "").Fetch(t.Context(), "https://rail.example/feed.atom")
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, "The night train is back", items[0].Title)
	assert.Equal(t, "From Friday the sleeper leaves at 9:40 pm.", items[0].Summary)
	assert.Equal(t, "https://rail.example/night-train", items[0].Link)
	assert.True(t, time.Date(2026, 12, 8, 12, 10, 0, 0, time.UTC).Equal(items[0].Time))
}

func TestFetchTakesScriptsOutOfASummary(t *testing.T) {
	web := &mockWeb{}
	web.On("Do", mock.Anything).Return(saved(t, "orbit.rss"), nil)
	items, err := feedreader.New(web, "").Fetch(t.Context(), "https://orbit.example/feed")
	require.NoError(t, err)
	require.Len(t, items, 2)
	assert.Equal(t, "<p>Hello</p>", items[1].Summary)
}

func TestFetchAsksTheLocalCopyOfTheSitesWhenThereIsOne(t *testing.T) {
	web := &mockWeb{}
	web.On("Do", mock.MatchedBy(func(req *http.Request) bool {
		return req.URL.String() == "http://sites:8080/go.dev/blog/feed.atom?page=1"
	})).Return(saved(t, "rail.atom"), nil)
	_, err := feedreader.New(web, "http://sites:8080").Fetch(t.Context(), "https://go.dev/blog/feed.atom?page=1")
	require.NoError(t, err)
	web.AssertExpectations(t)
}

func TestFetchAsksTheFeedsOwnSiteWhenThereIsNoLocalCopy(t *testing.T) {
	web := &mockWeb{}
	web.On("Do", mock.MatchedBy(func(req *http.Request) bool {
		return req.URL.String() == "https://go.dev/blog/feed.atom"
	})).Return(saved(t, "rail.atom"), nil)
	_, err := feedreader.New(web, "").Fetch(t.Context(), "https://go.dev/blog/feed.atom")
	require.NoError(t, err)
	web.AssertExpectations(t)
}

func TestFetchGivesUpAfterItsTimeLimit(t *testing.T) {
	web := &mockWeb{}
	web.On("Do", mock.MatchedBy(func(req *http.Request) bool {
		deadline, ok := req.Context().Deadline()
		return ok && time.Until(deadline) <= feedreader.Timeout
	})).Return(saved(t, "rail.atom"), nil)
	_, err := feedreader.New(web, "").Fetch(t.Context(), "https://rail.example/feed.atom")
	require.NoError(t, err)
	web.AssertExpectations(t)
}

func TestFetchSaysTheSiteIsUnreachableWhenItGivesNoFeed(t *testing.T) {
	answers := map[string]struct {
		res *http.Response
		err error
	}{
		"no answer":       {err: errors.New("connection refused")},
		"an error status": {res: &http.Response{StatusCode: http.StatusServiceUnavailable, Body: http.NoBody}},
		"a page, not a feed": {res: &http.Response{
			StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("<html><body>Hi</body></html>")),
		}},
		"an answer cut off": {res: &http.Response{
			StatusCode: http.StatusOK, Body: io.NopCloser(iotest.ErrReader(io.ErrUnexpectedEOF)),
		}},
	}
	for name, answer := range answers {
		t.Run(name, func(t *testing.T) {
			web := &mockWeb{}
			web.On("Do", mock.Anything).Return(answer.res, answer.err)
			items, err := feedreader.New(web, "").Fetch(t.Context(), "https://rail.example/feed.atom")
			require.ErrorIs(t, err, feedreader.ErrUnreachable)
			assert.Empty(t, items)
		})
	}
}

func TestFetchRefusesAWebAddressItCannotRead(t *testing.T) {
	_, err := feedreader.New(&mockWeb{}, "").Fetch(t.Context(), "https://rail.example/\x7f")
	require.ErrorIs(t, err, feedreader.ErrUnreachable)
}
