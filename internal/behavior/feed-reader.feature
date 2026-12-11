Feature: Feed reader

  Scenario: 01-5, part 1 of 3
    Given Go programming shows The Go Blog with Subscribe
    When you tap Subscribe
    Then a wait shows "Subscribing to The Go Blog" and "Fetching its items from go.dev".
