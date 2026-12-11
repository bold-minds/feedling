# Subscribe to a feed

Shows: With no feeds yet, you tap Browse feeds, pick a topic, tap Subscribe, wait while the feed is added, and its items arrive in All items.
Design: screens/no-feeds.html (16. No feeds yet)

## Journey
Given you open Feedling with no feeds yet, When you tap Browse feeds, tap the topic Trains & travel, tap Subscribe beside Branch Line Weekly and wait while it is added, Then Branch Line Weekly's items arrive in All items.

## Scenarios
1. Given you have no feeds yet, When you open Feedling, Then the first screen says "Welcome to Feedling" and "Pick a few feeds to start reading." with one Browse feeds button. (A33)
2. Given the first screen shows Browse feeds, When you tap Browse feeds, Then the topics show: Gardening 4 feeds, Trains & travel 3 feeds, Baking & cooking 5 feeds, Sky & space 3 feeds, Local news 4 feeds and Science 5 feeds. (A29)
3. Given the topics show Gardening, Trains & travel and four more, When you tap Trains & travel, Then it shows Branch Line Weekly ("Small railways, and the lines that are coming back."), Night Train Notes ("Sleeper trains, route by route.") and The Slow Rail ("Unhurried journeys by train, and where to stop."), each with Subscribe, and a description longer than the line wraps onto several lines instead of being cut off. (A30, A34)
4. Given you already follow The Slow Rail, When you open Trains & travel, Then The Slow Rail shows "Subscribed" in place of Subscribe and the other two keep Subscribe. (A30)
5. Given Trains & travel shows Branch Line Weekly with Subscribe, When you tap Subscribe, Then a wait shows "Subscribing to Branch Line Weekly" and "Fetching its items from branchline.example". (A32)
6. Given the wait for Branch Line Weekly is showing, When its items arrive, Then they show in All items, and Branch Line Weekly is listed in the hamburger menu with an unread count beside it. (A5, A25)
7. Given you subscribed to Branch Line Weekly, When you close Feedling and open it again, Then Branch Line Weekly is still in your feeds with its items. (A4)
8. Given you tap Subscribe on Night Train Notes, When the feed can't be fetched, Then Feedling says so and the feed is not added. (accepted P1, December 7th, 2026)

## Changelog
