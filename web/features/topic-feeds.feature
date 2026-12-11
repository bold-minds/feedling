Feature: Subscribe to a feed

  Scenario: 01-3
    Given the topics show Go programming 19 feeds, AI & agents 42 feeds and ten more
    When you tap Go programming
    Then it shows The Go Blog ("Official Go team blog"), Go Weekly ("The most-read Go newsletter: a hand-picked list of articles, tools and releases every week") and Dave Cheney ("Long-running Go writer; clear essays on error handling, API design and the language's habits") among its 19 feeds, each with Subscribe, and a description longer than the line wraps onto several lines instead of being cut off.

  Scenario: 01-4
    Given you already follow Dave Cheney, one of the 19 Go programming feeds
    When you open Go programming
    Then Dave Cheney shows "Subscribed" in place of Subscribe and The Go Blog and Go Weekly keep Subscribe.
