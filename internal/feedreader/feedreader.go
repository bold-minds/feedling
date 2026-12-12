// Package feedreader fetches a feed from the web. Until it reads RSS and Atom, it is built on a mock: it only asks the
// program's feed sites for the feed's host and path, and reads the answer as JSON items.
package feedreader

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// timeLimit is how long a fetch waits for the feed sites.
const timeLimit = 10 * time.Second

// Item is one item of a feed: its title, summary, link and time.
type Item struct {
	Title   string    `json:"title"`
	Summary string    `json:"summary"`
	Link    string    `json:"link"`
	Time    time.Time `json:"time"`
}

// Reader fetches feeds from the feed sites at one web address.
type Reader struct {
	sites string
}

// New returns a Reader asking the feed sites at the web address sites.
func New(sites string) *Reader {
	return &Reader{sites: sites}
}

// Fetch asks the feed sites for the host and path of the feed at address, and reads the answer as JSON items. It ends
// when ctx does, and in any case after the time limit.
func (r *Reader) Fetch(ctx context.Context, address string) ([]Item, error) {
	feed, err := url.Parse(address)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", address, err)
	}
	ctx, cancel := context.WithTimeout(ctx, timeLimit)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.sites+"/"+feed.Host+feed.Path, nil)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", address, err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", address, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %s: the site answered %d", address, res.StatusCode)
	}
	var items []Item
	if err = json.NewDecoder(res.Body).Decode(&items); err != nil {
		return nil, fmt.Errorf("read %s: %w", address, err)
	}
	return items, nil
}
