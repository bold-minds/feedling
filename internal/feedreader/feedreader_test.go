package feedreader_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bold-minds/feedling/internal/feedreader"
)

// feedSites answers the feed at /go.dev/blog/feed.atom with body, and anything else with 404.
func feedSites(t *testing.T, body string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /go.dev/blog/feed.atom", func(w http.ResponseWriter, _ *http.Request) {
		_, err := w.Write([]byte(body))
		assert.NoError(t, err)
	})
	sites := httptest.NewServer(mux)
	t.Cleanup(sites.Close)
	return sites
}

func Test_Reader_Fetch_Succeeds(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		body string
		want []feedreader.Item
	}{
		{
			name: "the feed's items",
			body: `[{"title":"Testing time","summary":"Without waiting.","link":"https://go.dev/blog/testing-time",` +
				`"time":"2026-06-18T09:00:00-07:00"},{"title":"Go 1.25","summary":"","link":"https://go.dev/blog/go1.25",` +
				`"time":"2026-08-12T16:00:00Z"}]`,
			want: []feedreader.Item{
				{
					Title: "Testing time", Summary: "Without waiting.", Link: "https://go.dev/blog/testing-time",
					Time: time.Date(2026, 6, 18, 16, 0, 0, 0, time.UTC),
				},
				{Title: "Go 1.25", Link: "https://go.dev/blog/go1.25", Time: time.Date(2026, 8, 12, 16, 0, 0, 0, time.UTC)},
			},
		},
		{name: "a feed with no items", body: `[]`, want: []feedreader.Item{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sites := feedSites(t, tc.body)
			reader := feedreader.New(sites.URL)

			// Act
			got, err := reader.Fetch(t.Context(), "https://go.dev/blog/feed.atom")

			// Assert
			require.NoError(t, err)
			require.Len(t, got, len(tc.want))
			for i := range tc.want {
				assert.Equal(t, tc.want[i].Title, got[i].Title)
				assert.Equal(t, tc.want[i].Summary, got[i].Summary)
				assert.Equal(t, tc.want[i].Link, got[i].Link)
				assert.True(t, tc.want[i].Time.Equal(got[i].Time), "time %v, want %v", got[i].Time, tc.want[i].Time)
			}
		})
	}
}

func Test_Reader_Fetch_Fails(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		address string
		body    string
		want    string
	}{
		{
			name:    "a feed the sites don't have",
			address: "https://go.dev/blog/other.atom",
			body:    `[]`,
			want:    "fetch https://go.dev/blog/other.atom: the site answered 404",
		},
		{
			name:    "an answer that isn't JSON items",
			address: "https://go.dev/blog/feed.atom",
			body:    `<feed></feed>`,
			want:    "read https://go.dev/blog/feed.atom: ",
		},
		{
			name:    "an address it can't read",
			address: "https://go.dev/%zz",
			body:    `[]`,
			want:    "fetch https://go.dev/%zz: ",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			sites := feedSites(t, tc.body)
			reader := feedreader.New(sites.URL)

			// Act
			got, err := reader.Fetch(t.Context(), tc.address)

			// Assert
			require.ErrorContains(t, err, tc.want)
			assert.Nil(t, got)
		})
	}
}

func Test_Reader_Fetch_WithNoSites_Fails(t *testing.T) {
	t.Parallel()

	// Arrange
	sites := feedSites(t, `[]`)
	sites.Close()
	reader := feedreader.New(sites.URL)

	// Act
	got, err := reader.Fetch(t.Context(), "https://go.dev/blog/feed.atom")

	// Assert
	require.ErrorContains(t, err, "fetch https://go.dev/blog/feed.atom: ")
	assert.Nil(t, got)
}

func Test_Reader_Fetch_WithACancelledContext_Fails(t *testing.T) {
	t.Parallel()

	// Arrange
	// The sites answer, so only the context can end the fetch.
	sites := feedSites(t, `[]`)
	reader := feedreader.New(sites.URL)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	// Act
	got, err := reader.Fetch(ctx, "https://go.dev/blog/feed.atom")

	// Assert
	require.ErrorIs(t, err, context.Canceled)
	require.ErrorContains(t, err, "fetch https://go.dev/blog/feed.atom: ")
	assert.Nil(t, got)
}
