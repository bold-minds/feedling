package store_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/bold-minds/feedling/internal/store"
)

// mockWriter stands in for the data folder a save writes to.
type mockWriter struct{ mock.Mock }

func (m *mockWriter) WriteFile(name string, data []byte) error {
	return m.Called(name, string(data)).Error(0)
}

var (
	slowRail = store.Feed{ID: "the-slow-rail", Name: "The Slow Rail", Topic: "trains-and-travel"}
	goBlog   = store.Feed{ID: "the-go-blog", Name: "The Go Blog", Topic: "go-programming"}
	night    = store.Item{
		Feed: "the-slow-rail", Title: "The night train", Summary: "Back from Friday.",
		Link: "https://slowrail.example/night", Time: time.Date(2026, 12, 8, 12, 10, 0, 0, time.UTC), Starred: true,
	}
	testing1 = store.Item{
		Feed: "the-go-blog", Title: "Testing time", Link: "https://go.dev/blog/testing-time",
		Time: time.Date(2026, 6, 18, 16, 0, 0, 0, time.UTC),
	}
)

const (
	slowRailJSON = `[{"id":"the-slow-rail","name":"The Slow Rail","topic":"trains-and-travel"}]`
	nightJSON    = `[{"feed":"the-slow-rail","title":"The night train","summary":"Back from Friday.",` +
		`"link":"https://slowrail.example/night","time":"2026-12-08T12:10:00Z","read":false,"starred":true}]`
)

func Test_Open_Succeeds(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		files     fstest.MapFS
		wantFeeds []store.Feed
		wantItems []store.Item
	}{
		{name: "no files the first time", files: fstest.MapFS{}, wantFeeds: []store.Feed{}, wantItems: []store.Item{}},
		{
			name: "feeds.json and items.json",
			files: fstest.MapFS{
				"feeds.json": {Data: []byte(slowRailJSON)},
				"items.json": {Data: []byte(nightJSON)},
			},
			wantFeeds: []store.Feed{slowRail},
			wantItems: []store.Item{night},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			write := &mockWriter{}

			// Act
			files, err := store.Open(tc.files, write)

			// Assert
			require.NoError(t, err)
			assert.Equal(t, tc.wantFeeds, files.Feeds())
			assert.Equal(t, tc.wantItems, files.Items())
			write.AssertExpectations(t)
		})
	}
}

func Test_Open_Fails(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		files fstest.MapFS
		want  string
	}{
		{name: "a feeds.json it can't read", files: fstest.MapFS{"feeds.json": {Data: []byte("{not json")}},
			want: "read feeds.json: "},
		{
			name: "an items.json it can't read",
			files: fstest.MapFS{
				"feeds.json": {Data: []byte(slowRailJSON)},
				"items.json": {Data: []byte("{not json")},
			},
			want: "read items.json: ",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			write := &mockWriter{}

			// Act
			files, err := store.Open(tc.files, write)

			// Assert
			require.ErrorContains(t, err, tc.want)
			assert.Nil(t, files)
		})
	}
}

func Test_Files_SaveFeeds_Succeeds(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		files fstest.MapFS
		saved []store.Feed
		json  string
	}{
		{name: "a first feed", files: fstest.MapFS{}, saved: []store.Feed{goBlog},
			json: `[{"id":"the-go-blog","name":"The Go Blog","topic":"go-programming"}]`},
		{
			name: "a feed beside one kept", files: fstest.MapFS{"feeds.json": {Data: []byte(slowRailJSON)}},
			saved: []store.Feed{slowRail, goBlog},
			json: `[{"id":"the-slow-rail","name":"The Slow Rail","topic":"trains-and-travel"},` +
				`{"id":"the-go-blog","name":"The Go Blog","topic":"go-programming"}]`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			write := &mockWriter{}
			write.On("WriteFile", "feeds.json", tc.json).Return(nil)
			files, err := store.Open(tc.files, write)
			require.NoError(t, err)

			// Act
			err = files.SaveFeeds(tc.saved)

			// Assert
			require.NoError(t, err)
			assert.Equal(t, tc.saved, files.Feeds())
			write.AssertExpectations(t)
		})
	}
}

func Test_Files_SaveFeeds_Fails(t *testing.T) {
	t.Parallel()

	// Arrange
	write := &mockWriter{}
	write.On("WriteFile", "feeds.json", mock.Anything).Return(errors.New("disk full"))
	files, err := store.Open(fstest.MapFS{"feeds.json": {Data: []byte(slowRailJSON)}}, write)
	require.NoError(t, err)

	// Act
	err = files.SaveFeeds([]store.Feed{slowRail, goBlog})

	// Assert
	require.EqualError(t, err, "save feeds.json: disk full")
	assert.Equal(t, []store.Feed{slowRail}, files.Feeds())
	write.AssertExpectations(t)
}

func Test_Files_SaveItems_Succeeds(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		files fstest.MapFS
		saved []store.Item
		json  string
	}{
		{name: "a first item", files: fstest.MapFS{}, saved: []store.Item{testing1},
			json: `[{"feed":"the-go-blog","title":"Testing time","summary":"","link":"https://go.dev/blog/testing-time",` +
				`"time":"2026-06-18T16:00:00Z","read":false,"starred":false}]`},
		{
			name: "an item beside one kept", files: fstest.MapFS{"items.json": {Data: []byte(nightJSON)}},
			saved: []store.Item{night, testing1},
			json: nightJSON[:len(nightJSON)-1] + `,{"feed":"the-go-blog","title":"Testing time","summary":"",` +
				`"link":"https://go.dev/blog/testing-time","time":"2026-06-18T16:00:00Z","read":false,"starred":false}]`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			write := &mockWriter{}
			write.On("WriteFile", "items.json", tc.json).Return(nil)
			files, err := store.Open(tc.files, write)
			require.NoError(t, err)

			// Act
			err = files.SaveItems(tc.saved)

			// Assert
			require.NoError(t, err)
			assert.Equal(t, tc.saved, files.Items())
			write.AssertExpectations(t)
		})
	}
}

func Test_Files_SaveItems_Fails(t *testing.T) {
	t.Parallel()

	// Arrange
	write := &mockWriter{}
	write.On("WriteFile", "items.json", mock.Anything).Return(errors.New("disk full"))
	files, err := store.Open(fstest.MapFS{"items.json": {Data: []byte(nightJSON)}}, write)
	require.NoError(t, err)

	// Act
	err = files.SaveItems([]store.Item{night, testing1})

	// Assert
	require.EqualError(t, err, "save items.json: disk full")
	assert.Equal(t, []store.Item{night}, files.Items())
	write.AssertExpectations(t)
}

func Test_Dir_WriteFile_Succeeds(t *testing.T) {
	t.Parallel()

	// Arrange
	dir := t.TempDir()

	// Act
	err := store.Dir(dir).WriteFile("feeds.json", []byte(slowRailJSON))

	// Assert
	require.NoError(t, err)
	saved, err := os.ReadFile(filepath.Join(dir, "feeds.json"))
	require.NoError(t, err)
	assert.JSONEq(t, slowRailJSON, string(saved))
}

func Test_Dir_WriteFile_WithAFileThere_Succeeds(t *testing.T) {
	t.Parallel()

	// Arrange
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "feeds.json"), []byte(`[]`), 0o600))

	// Act
	err := store.Dir(dir).WriteFile("feeds.json", []byte(slowRailJSON))

	// Assert
	require.NoError(t, err)
	saved, err := os.ReadFile(filepath.Join(dir, "feeds.json"))
	require.NoError(t, err)
	assert.JSONEq(t, slowRailJSON, string(saved))
	left, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Len(t, left, 1, "only feeds.json is left in the folder")
}

func Test_Dir_WriteFile_Fails(t *testing.T) {
	t.Parallel()

	// Arrange
	dir := filepath.Join(t.TempDir(), "gone")

	// Act
	err := store.Dir(dir).WriteFile("feeds.json", []byte(slowRailJSON))

	// Assert
	require.ErrorContains(t, err, "write feeds.json: ")
	assert.NoDirExists(t, dir)
}
