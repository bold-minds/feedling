package store_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bold-minds/feedling/internal/store"
)

func TestOpenHoldsNoFeedsTheFirstTime(t *testing.T) {
	files, err := store.Open(fstest.MapFS{})
	require.NoError(t, err)
	assert.Empty(t, files.Feeds())
}

func TestOpenReadsFeedsJSON(t *testing.T) {
	saved := `[{"id":"the-slow-rail","name":"The Slow Rail","topic":"trains-and-travel"}]`
	files, err := store.Open(fstest.MapFS{"feeds.json": {Data: []byte(saved)}})
	require.NoError(t, err)
	assert.Equal(t, []store.Feed{{ID: "the-slow-rail", Name: "The Slow Rail", Topic: "trains-and-travel"}}, files.Feeds())
}

func TestOpenFailsOnAFeedsFileItCannotRead(t *testing.T) {
	_, err := store.Open(fstest.MapFS{"feeds.json": {Data: []byte("{not json")}})
	assert.Error(t, err)
}
