package routes

// feedAnswer is a feed in an answer to GET /api/feeds.
type feedAnswer struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Topic       string `json:"topic"`
	UnreadCount int    `json:"unread_count"`
}
