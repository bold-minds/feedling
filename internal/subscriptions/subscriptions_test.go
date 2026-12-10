package subscriptions_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/bold-minds/feedling/internal/store"
	"github.com/bold-minds/feedling/internal/subscriptions"
)

// mockFiles stands in for what the data files held.
type mockFiles struct{ mock.Mock }

func (m *mockFiles) Feeds() []store.Feed {
	feeds, _ := m.Called().Get(0).([]store.Feed)
	return feeds
}

func TestFeedsAreWhatTheFilesHeld(t *testing.T) {
	held := []store.Feed{{ID: "orbit-notes", Name: "Orbit Notes", Topic: "sky-and-space"}}
	files := &mockFiles{}
	files.On("Feeds").Return(held)
	assert.Equal(t, held, subscriptions.New(files).Feeds())
	files.AssertExpectations(t)
}
