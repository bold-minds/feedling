package subscriptions

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

// Topic is a subject that comes with the app, with the feeds on it.
type Topic struct {
	ID    string      `json:"id"`
	Name  string      `json:"name"`
	Feeds []TopicFeed `json:"feeds"`
}

// TopicFeed is a feed that comes with the app: its id, name, one line on it and web address, and whether you follow it.
// The web address is never sent in an answer.
type TopicFeed struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	About      string `json:"about"`
	URL        string `json:"-"`
	Subscribed bool   `json:"subscribed"`
}

// data is topics.json, the topics and feeds that come with the app.
//
//go:embed topics.json
var data []byte

// topics are the topics that come with the app, read once from topics.json.
var topics = mustRead(defaults)

// mustRead returns what read gives; topics.json is part of the build, so a file that can't be read is a defect.
func mustRead(read func() ([]Topic, error)) []Topic {
	t, err := read()
	if err != nil {
		panic(err)
	}
	return t
}

// defaults reads the topics and feeds out of topics.json, in its order.
func defaults() ([]Topic, error) {
	var file struct {
		Topics []struct {
			ID    string `json:"id"`
			Name  string `json:"name"`
			Feeds []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
				Feed string `json:"feed"`
				Why  string `json:"why"`
			} `json:"feeds"`
		} `json:"topics"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("read topics.json: %w", err)
	}
	read := make([]Topic, 0, len(file.Topics))
	for _, t := range file.Topics {
		feeds := make([]TopicFeed, 0, len(t.Feeds))
		for _, f := range t.Feeds {
			feeds = append(feeds, TopicFeed{ID: f.ID, Name: f.Name, About: f.Why, URL: f.Feed})
		}
		read = append(read, Topic{ID: t.ID, Name: t.Name, Feeds: feeds})
	}
	return read, nil
}
