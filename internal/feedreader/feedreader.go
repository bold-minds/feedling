// Package feedreader fetches a feed from the web and reads its RSS or Atom into items.
package feedreader

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/microcosm-cc/bluemonday"
	"github.com/mmcdole/gofeed"
)

// Timeout is the longest a call to a feed's site may take.
const Timeout = 15 * time.Second

// maxFeedBytes is the most a feed may hold; a site that sends more is not sending a feed.
const maxFeedBytes = 10 << 20

// ErrUnreachable is what a fetch fails with when the feed's site didn't answer, or sent nothing Feedling can read.
var ErrUnreachable = errors.New("the feed's site didn't answer, or sent nothing Feedling can read")

// clean takes everything unsafe out of a feed's HTML, so the site only ever gets safe HTML.
var clean = bluemonday.UGCPolicy()

// Item is one entry of a feed, as Feedling keeps it.
type Item struct {
	Title   string
	Summary string
	Link    string
	Time    time.Time
}

// web is the one call Client makes on the web.
type web interface {
	Do(req *http.Request) (*http.Response, error)
}

// Client reads feeds from the web.
type Client struct {
	web   web
	sites string
}

// New returns a Client that asks the web through w. A non-empty sites is the address of a local copy of the feed
// sites, which it asks in place of each feed's own site.
func New(w web, sites string) *Client {
	return &Client{web: w, sites: sites}
}

// Fetch reads the feed at address into its items, giving up after Timeout. It fails with ErrUnreachable when the
// site doesn't answer, answers with an error, or sends something that isn't an RSS or Atom feed.
func (c *Client) Fetch(ctx context.Context, address string) ([]Item, error) {
	ctx, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()
	body, err := c.get(ctx, address)
	if err != nil {
		return nil, fmt.Errorf("%w: ask for %s: %w", ErrUnreachable, address, err)
	}
	feed, err := gofeed.NewParser().ParseString(body)
	if err != nil {
		return nil, fmt.Errorf("%w: read %s: %w", ErrUnreachable, address, err)
	}
	items := make([]Item, 0, len(feed.Items))
	for _, entry := range feed.Items {
		items = append(items, Item{
			Title: entry.Title, Summary: clean.Sanitize(entry.Description), Link: entry.Link, Time: whenOf(entry),
		})
	}
	return items, nil
}

// get returns what the site at address sent, which a site that answers with an error status didn't send.
func (c *Client) get(ctx context.Context, address string) (string, error) {
	where, err := c.where(address)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, where, nil)
	if err != nil {
		return "", fmt.Errorf("make the request: %w", err)
	}
	res, err := c.web.Do(req)
	if err != nil {
		return "", fmt.Errorf("get the answer: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the site answered %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxFeedBytes))
	if err != nil {
		return "", fmt.Errorf("read the answer: %w", err)
	}
	return string(body), nil
}

// where is the address to ask for the feed at address: the local copy of its site's file when there is a local copy,
// else the address itself.
func (c *Client) where(address string) (string, error) {
	if c.sites == "" {
		return address, nil
	}
	parsed, err := url.Parse(address)
	if err != nil {
		return "", fmt.Errorf("read the web address: %w", err)
	}
	return c.sites + "/" + parsed.Host + parsed.RequestURI(), nil
}

// whenOf is when the feed published the entry, or last updated it, and the zero time when it says neither.
func whenOf(entry *gofeed.Item) time.Time {
	if entry.PublishedParsed != nil {
		return *entry.PublishedParsed
	}
	if entry.UpdatedParsed != nil {
		return *entry.UpdatedParsed
	}
	return time.Time{}
}
