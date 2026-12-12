Feature: Subscribe to a feed through the Feedling program

  Scenario: Subscribing through the API saves the feed with its items
    Given Go programming shows The Go Blog with Subscribe
    When you subscribe to The Go Blog with POST /api/feeds
    Then the answer is 201 with The Go Blog and 3 unread, and it is in your feeds and shows Subscribed
