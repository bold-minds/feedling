// Package store keeps everything Feedling saves, in the data files beside the Feedling program.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
)

// Feed is a feed you follow: its id from the topics, the name you gave it and the topic it came from.
type Feed struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Topic string `json:"topic"`
}

// Files holds what the data files held when Feedling started.
type Files struct {
	feeds []Feed
}

// Open reads feeds.json in the data folder fsys holds, which holds no feeds the first time, when there is no such file.
func Open(fsys fs.FS) (*Files, error) {
	saved, err := fs.ReadFile(fsys, "feeds.json")
	f := &Files{feeds: []Feed{}}
	if errors.Is(err, fs.ErrNotExist) {
		return f, nil
	}
	if err == nil {
		err = json.Unmarshal(saved, &f.feeds)
	}
	if err != nil {
		return nil, fmt.Errorf("read feeds.json: %w", err)
	}
	return f, nil
}

// Feeds returns the feeds you follow, in the order they were saved.
func (f *Files) Feeds() []Feed {
	return f.feeds
}
