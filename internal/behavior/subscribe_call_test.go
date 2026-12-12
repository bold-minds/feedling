//go:build behavior

package behavior_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/cucumber/godog"
	"github.com/stretchr/testify/require"
)

// answerKey holds the answer to the call a scenario made, for its Then.
type answerKey struct{}

// knownFeedsKey holds the topics' feeds the Given looked up, by feed name, for the steps after it.
type knownFeedsKey struct{}

// answer is what the Feedling program sent back.
type answer struct {
	status int
	body   string
}

// topicFeed is a topic's feed as GET /api/topics gives it, with its topic.
type topicFeed struct {
	TopicID    string
	TopicName  string
	ID         string
	Name       string
	Subscribed bool
}

// listedFeed is a feed as GET /api/feeds lists it, without its unread count.
type listedFeed struct{ ID, Name, Topic string }

// topicsAnswer is GET /api/topics.
type topicsAnswer struct {
	Topics []struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Feeds []struct {
			ID         string `json:"id"`
			Name       string `json:"name"`
			Subscribed bool   `json:"subscribed"`
		} `json:"feeds"`
	} `json:"topics"`
}

// subscribedFeed is a feed as POST /api/feeds and GET /api/feeds give it: unread_count is the items it brought.
type subscribedFeed struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Topic       string `json:"topic"`
	UnreadCount int    `json:"unread_count"`
}

// feedsAnswer is GET /api/feeds.
type feedsAnswer struct {
	Feeds []subscribedFeed `json:"feeds"`
}

// askFeedling sends one request to the Feedling program, which Docker Compose publishes at PROGRAM_PORT.
func askFeedling(ctx context.Context, method, path, body string) (answer, error) {
	port := os.Getenv("PROGRAM_PORT")
	if port == "" {
		port = "4398"
	}
	req, err := http.NewRequestWithContext(ctx, method, "http://127.0.0.1:"+port+path, strings.NewReader(body))
	if err != nil {
		return answer{}, fmt.Errorf("ask %s %s: %w", method, path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return answer{}, fmt.Errorf("ask %s %s: %w", method, path, err)
	}
	defer res.Body.Close()
	read, err := io.ReadAll(res.Body)
	if err != nil {
		return answer{}, fmt.Errorf("read %s %s: %w", method, path, err)
	}
	return answer{status: res.StatusCode, body: string(read)}, nil
}

// subscribeCallSteps adds the steps of the scenario that subscribes through POST /api/feeds.
func subscribeCallSteps(sc *godog.ScenarioContext) {
	sc.Step(`^(.+) shows (.+) with Subscribe$`, topicShowsFeedWithSubscribe)
	sc.Step(`^you subscribe to (.+) with POST /api/feeds$`, subscribeToFeed)
	sc.Step(`^the answer is (\d+) with (.+) and (\d+) unread, and it is in your feeds and shows Subscribed$`,
		feedIsSubscribed)
}

// getTopics asks GET /api/topics and decodes it.
func getTopics(ctx context.Context) (topicsAnswer, error) {
	got, err := askFeedling(ctx, http.MethodGet, "/api/topics", "")
	if err != nil {
		return topicsAnswer{}, err
	}
	var topics topicsAnswer
	if err = json.Unmarshal([]byte(got.body), &topics); err != nil {
		return topicsAnswer{}, fmt.Errorf("decode GET /api/topics: %w: %s", err, got.body)
	}
	return topics, nil
}

func topicShowsFeedWithSubscribe(ctx context.Context, topicName, feedName string) (context.Context, error) {
	t := godog.T(ctx)
	topics, err := getTopics(ctx)
	require.NoError(t, err)
	feed, found := findFeed(topics, topicName, feedName)
	require.True(t, found, "the topics show no %s in %s", feedName, topicName)
	require.False(t, feed.Subscribed, "%s shows Subscribed already", feedName)
	known := map[string]topicFeed{feedName: feed}
	return context.WithValue(ctx, knownFeedsKey{}, known), nil
}

func subscribeToFeed(ctx context.Context, feedName string) (context.Context, error) {
	known, _ := ctx.Value(knownFeedsKey{}).(map[string]topicFeed)
	feed, ok := known[feedName]
	require.True(godog.T(ctx), ok, "no feed named %s was looked up", feedName)
	body, err := json.Marshal(map[string]string{"feed": feed.ID})
	require.NoError(godog.T(ctx), err)
	got, err := askFeedling(ctx, http.MethodPost, "/api/feeds", string(body))
	return context.WithValue(ctx, answerKey{}, got), err
}

func feedIsSubscribed(ctx context.Context, status int, feedName string, unread int) error {
	t := godog.T(ctx)
	got, ok := ctx.Value(answerKey{}).(answer)
	require.True(t, ok, "no answer to the call")
	known, _ := ctx.Value(knownFeedsKey{}).(map[string]topicFeed)
	feed, ok := known[feedName]
	require.True(t, ok, "no feed named %s was looked up", feedName)

	require.Equal(t, status, got.status, got.body)
	var created subscribedFeed
	require.NoError(t, json.Unmarshal([]byte(got.body), &created), got.body)
	require.Equal(t, subscribedFeed{ID: feed.ID, Name: feedName, Topic: feed.TopicID, UnreadCount: unread}, created)

	listed, err := askFeedling(ctx, http.MethodGet, "/api/feeds", "")
	require.NoError(t, err)
	var feeds feedsAnswer
	require.NoError(t, json.Unmarshal([]byte(listed.body), &feeds), listed.body)
	// The scenario claims only that it is in your feeds, so its id, name and topic are compared.
	require.Contains(t, listedFeeds(feeds), listedFeed{ID: feed.ID, Name: feedName, Topic: feed.TopicID})

	topics, err := getTopics(ctx)
	require.NoError(t, err)
	subscribed := feed
	subscribed.Subscribed = true
	require.Contains(t, allFeeds(topics), subscribed, "%s doesn't show Subscribed", feedName)
	return nil
}

// findFeed finds a feed of a topic by their names, as GET /api/topics shows it.
func findFeed(topics topicsAnswer, topicName, feedName string) (topicFeed, bool) {
	all := allFeeds(topics)
	i := slices.IndexFunc(all, func(f topicFeed) bool { return f.TopicName == topicName && f.Name == feedName })
	if i < 0 {
		return topicFeed{}, false
	}
	return all[i], true
}

// allFeeds lists every feed of every topic, each with its topic.
func allFeeds(topics topicsAnswer) []topicFeed {
	var all []topicFeed
	for _, topic := range topics.Topics {
		for _, f := range topic.Feeds {
			all = append(all, topicFeed{
				TopicID: topic.ID, TopicName: topic.Name, ID: f.ID, Name: f.Name, Subscribed: f.Subscribed,
			})
		}
	}
	return all
}

// listedFeeds is each feed GET /api/feeds lists, without its unread count.
func listedFeeds(feeds feedsAnswer) []listedFeed {
	var listed []listedFeed
	for _, f := range feeds.Feeds {
		listed = append(listed, listedFeed{ID: f.ID, Name: f.Name, Topic: f.Topic})
	}
	return listed
}
