// Package store keeps everything Feedling saves, in the data files beside the Feedling program.
package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sync"
	"time"

	"github.com/natefinch/atomic"
)

// Feed is a feed you follow: its id from the topics, the name you gave it and the topic it came from.
type Feed struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Topic string `json:"topic"`
}

// Item is an item of a feed you follow: its feed's id, title, summary, link and time, read or not, starred or not.
type Item struct {
	Feed    string    `json:"feed"`
	Title   string    `json:"title"`
	Summary string    `json:"summary"`
	Link    string    `json:"link"`
	Time    time.Time `json:"time"`
	Read    bool      `json:"read"`
	Starred bool      `json:"starred"`
}

// writer is the one call a save makes on the data folder: write a whole file.
type writer interface {
	WriteFile(name string, data []byte) error
}

// Files holds what the data files hold: what they held when Feedling started, and each save since.
type Files struct {
	write writer

	mu    sync.RWMutex
	feeds []Feed
	items []Item
}

// Open reads feeds.json and items.json in the data folder fsys holds, which hold nothing the first time, when there
// are no such files; each later save goes to write.
func Open(fsys fs.FS, write writer) (*Files, error) {
	f := &Files{write: write, feeds: []Feed{}, items: []Item{}}
	if err := read(fsys, "feeds.json", &f.feeds); err != nil {
		return nil, err
	}
	if err := read(fsys, "items.json", &f.items); err != nil {
		return nil, err
	}
	return f, nil
}

// read decodes the file name into into, leaving it as it was when there is no such file.
func read(fsys fs.FS, name string, into any) error {
	saved, err := fs.ReadFile(fsys, name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err == nil {
		err = json.Unmarshal(saved, into)
	}
	if err != nil {
		return fmt.Errorf("read %s: %w", name, err)
	}
	return nil
}

// Feeds returns the feeds you follow, in the order they were saved. Never change what it returns.
func (f *Files) Feeds() []Feed {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.feeds
}

// Items returns every item kept, in the order they were saved. Never change what it returns.
func (f *Files) Items() []Item {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.items
}

// SaveFeeds saves feeds whole as feeds.json; when it can't, the feeds stay what they were.
func (f *Files) SaveFeeds(feeds []Feed) error {
	return save(f, "feeds.json", &f.feeds, feeds)
}

// SaveItems saves items whole as items.json; when it can't, the items stay what they were.
func (f *Files) SaveItems(items []Item) error {
	return save(f, "items.json", &f.items, items)
}

// save writes saved whole as the file name, then holds it in place of *held, the lock held throughout so two saves
// of one file end with the file and what is held the same.
func save[T any](f *Files, name string, held *[]T, saved []T) error {
	data, err := json.Marshal(saved)
	if err != nil {
		return fmt.Errorf("save %s: %w", name, err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if err = f.write.WriteFile(name, data); err != nil {
		return fmt.Errorf("save %s: %w", name, err)
	}
	*held = saved
	return nil
}

// Dir is the data folder, by its path.
type Dir string

// WriteFile writes data whole to a new file in the folder, which then takes the old file name's place, so a save
// never leaves half a file.
func (d Dir) WriteFile(name string, data []byte) error {
	if err := atomic.WriteFile(filepath.Join(string(d), name), bytes.NewReader(data)); err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}
	return nil
}
