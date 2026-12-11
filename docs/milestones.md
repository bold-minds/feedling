# Milestones: Feedling

## Milestone 1: Follow feeds and read them
After it, you can: open Feedling, tap Browse feeds, pick a topic, Subscribe to a feed, and read every feed in All items, opening a headline to see its summary and Read article.
Requirements: A1, A3, A4, A5, A6, A7, A9, A11, A25, A29, A30, A32, A33, A34, A38, A39
Flows:
- `first-feed`: With no feeds yet, tap Browse feeds, pick a topic, tap Subscribe, wait while it is added, and its items arrive in All items.
- `read-all-items`: Open All items and scroll the headlines; each one that scrolls out of view counts as read, and the unread counts fall.
- `open-a-headline`: Tap a headline to open it in place with its summary; Read article opens the whole article.
Parts:
- adds `Router` in `Web app`: the addresses of All items, Browse feeds and a topic
- adds `Screens` in `Web app`: the hamburger menu on the logo line with All items and each feed's unread count, All items in list view, No feeds yet, Browse feeds, a topic with Subscribe, Subscribing and the opened item
- adds `Read tracker` in `Web app`: a headline counts as read once it scrolls out of view
- adds `App state` in `Web app`: the items, the unread counts and your feeds
- adds `API client` in `Web app`: the calls for items, read marks, feeds and topics
- adds `Routes` in `Feedling program`: the web app's pages, and the API's items, feeds and topics
- adds `Reading` in `Feedling program`: All items in one stream, newest first, the read marks and the unread counts
- adds `Subscriptions` in `Feedling program`: the topics and their feeds, and subscribing to one
- adds `Feed reader` in `Feedling program`: fetches a feed and reads its RSS or Atom
- adds `Refresher` in `Feedling program`: reads every feed again when Feedling starts, then every 30 minutes
- adds `Store` in `Feedling program`: keeps your feeds, their items and what you've read in your data files
Arrows:
- adds (1) `Web app` -> `Feedling program`: the pages, then items, read marks, feeds and topics
- adds (2) `Feedling program` -> `Your data files`: feeds.json and items.json
- adds (3) `Feedling program` -> `Feed sites on the web`: each subscribed feed's latest items
- adds (5) `Web app` -> `Browser tab`: Read article opens the whole article in a new tab
- adds (a) `Router` -> `Screens`: the screen to show
- adds (b) `Screens` -> `Read tracker`: watch and unwatch each headline
- adds (c) `Screens` -> `App state`: open a list, Subscribe, Read article
- adds (d) `Read tracker` -> `App state`: the headlines read as they leave view
- adds (e) `App state` -> `Screens`: the lists, counts and feeds changed
- adds (f) `App state` -> `API client`: items.list, items.change to mark read, feeds.list, feeds.create and topics.list
- adds (g) `Routes` -> `Reading`: Items, ChangeItem to mark read, UnreadCounts
- adds (h) `Routes` -> `Subscriptions`: Feeds, AddFeed, Topics
- adds (i) `Refresher` -> `Subscriptions`: Refresh, when Feedling starts and every 30 minutes
- adds (j) `Subscriptions` -> `Feed reader`: Fetch, each feed's web address
- adds (k) `Reading` -> `Store`: read marks; back the items and counts
- adds (l) `Subscriptions` -> `Store`: your feeds and their new items
Frame:
- open: open Feedling's address in your browser on this computer; it opens to All items, or No feeds yet the first time (A3, A33)
- update: the new version takes over the next time you open Feedling; what each device saved stays on it (A4)

## Milestone 2: Star, share and catch up
After it, you can: star an item and find it in Starred after it's read, Share it, and Mark all read with Undo.
Requirements: A12, A14, A15, A16, A17, A18
Flows:
- `star-and-keep`: Star an opened item; once read it leaves All items but stays in Starred, and an empty Starred says how to star one.
- `share-an-item`: Tap Share on an opened item and send it by Copy link, Email or another app.
- `mark-all-read-and-undo`: Tap Mark all read at the right of the title line, then Undo to bring the items back.
Parts:
- changes `Router` in `Web app`: Starred's address
- changes `Screens` in `Web app`: star on the opened item, Starred and how to star one when it's empty, Share, Mark all read and Undo
- changes `App state` in `Web app`: star, Mark all read and Undo
- changes `API client` in `Web app`: the calls for stars and read batches
- changes `Routes` in `Feedling program`: the API's stars and read batches
- changes `Reading` in `Feedling program`: starred as a mark of its own, Starred, and the last read batch with its Undo
- changes `Store` in `Feedling program`: keeps stars, read or not
Arrows:
- adds (4) `Web app` -> `Your email app`: Email on the Share screen, an item's title and link
- adds (6) `Web app` -> `Other apps`: another app on the Share screen, where the browser has a share menu
- changes (1) `Web app` -> `Feedling program`: stars and read batches too
- changes (c) `Screens` -> `App state`: star, Mark all read and Undo
- changes (f) `App state` -> `API client`: items.change to star, readBatches.create and readBatches.delete
- changes (g) `Routes` -> `Reading`: ChangeItem to star, NewReadBatch, DeleteReadBatch
- changes (k) `Reading` -> `Store`: stars, and a read batch's items

## Milestone 3: Read your way
After it, you can: open Settings in the hamburger menu to pick View, Sort and Open articles in, read the expanded view, and read an article in Feedling or the browser, with a button for the other way.
Requirements: A8, A10, A13, A19, A20, A21, A22, A35, A36, A37
Flows:
- `choose-settings`: Open Settings in the hamburger menu and pick View (List or Expanded), Sort (Newest or Oldest) and Open articles in (Feedling or Browser).
- `read-expanded`: In expanded view, read each item's summary with Read article; each is marked read as you scroll past.
- `read-in-feedling`: Tap Read article to read the whole article inside Feedling, with a button to open it in the browser instead, or the other way round.
Parts:
- changes `Router` in `Web app`: the address of Article in Feedling
- changes `Screens` in `Web app`: Settings in the hamburger menu, the expanded view, and Article in Feedling with a button for the browser
- changes `Read tracker` in `Web app`: in expanded view, an item counts as read once it scrolls past
- changes `App state` in `Web app`: your settings
- changes `API client` in `Web app`: the calls for your settings and a whole article
- changes `Routes` in `Feedling program`: the API's settings and an item's article
- changes `Reading` in `Feedling program`: newest or oldest first, and your settings
- changes `Subscriptions` in `Feedling program`: a whole article, for Feedling to show
- changes `Feed reader` in `Feedling program`: fetches a whole article
- changes `Store` in `Feedling program`: keeps your settings in settings.json
Arrows:
- changes (1) `Web app` -> `Feedling program`: your settings and whole articles too
- changes (2) `Feedling program` -> `Your data files`: settings.json too
- changes (3) `Feedling program` -> `Feed sites on the web`: the whole article, to read it in Feedling
- changes (c) `Screens` -> `App state`: change a setting
- changes (f) `App state` -> `API client`: settings.get, settings.replace and items.article
- changes (g) `Routes` -> `Reading`: Settings, ReplaceSettings, and Items oldest first
- changes (h) `Routes` -> `Subscriptions`: Article
- changes (j) `Subscriptions` -> `Feed reader`: Article, the article's web address
- changes (k) `Reading` -> `Store`: your settings

## Milestone 4: Preview and tidy your feeds
After it, you can: open one feed, Preview a feed's 3 latest items before you Subscribe, rename a feed by double-clicking its name, and unsubscribe from it.
Requirements: A26, A27, A28, A31
Flows:
- `read-one-feed`: Tap a feed in the hamburger menu to read only its items, with Mark all read just below its name.
- `preview-then-subscribe`: On a topic, tap Preview to see a feed's 3 latest items without subscribing, then Subscribe beside it.
- `rename-a-feed`: Double-click a feed's name and type its new name.
- `unsubscribe`: Tap the unsubscribe icon at the right of a feed's name and the feed leaves the hamburger menu.
Parts:
- changes `Router` in `Web app`: One feed's address
- changes `Screens` in `Web app`: One feed with Mark all read just below its name, Preview on a topic, renaming a feed by double-clicking its name, and the unsubscribe icon
- changes `App state` in `Web app`: Preview, rename and unsubscribe
- changes `API client` in `Web app`: the calls to preview, rename and unsubscribe from a feed
- changes `Routes` in `Feedling program`: the API's feed changes, unsubscribes and a topic feed's items
- changes `Reading` in `Feedling program`: one feed's items, and Mark all read on one feed
- changes `Subscriptions` in `Feedling program`: Preview's 3 latest items, kept nowhere; renaming and unsubscribing
- changes `Store` in `Feedling program`: keeps a feed's new name and lets an unsubscribed feed go
Arrows:
- changes (1) `Web app` -> `Feedling program`: renames, unsubscribes and previews too
- changes (3) `Feedling program` -> `Feed sites on the web`: a feed's 3 latest items, without subscribing
- changes (c) `Screens` -> `App state`: Preview, rename and unsubscribe
- changes (f) `App state` -> `API client`: topics.feedItems, feeds.change and feeds.delete
- changes (g) `Routes` -> `Reading`: one feed's Items, and NewReadBatch for one feed
- changes (h) `Routes` -> `Subscriptions`: ChangeFeed, RemoveFeed, TopicFeedItems
- changes (l) `Subscriptions` -> `Store`: new names and unsubscribes

## Milestone 5: Read offline
After it, you can: read with no connection: All items says you're offline and shows the items saved on this device, up to 2,000.
Requirements: A23, A24
Flows:
- `read-offline`: With no connection, open Feedling and read the saved items, unread newest first, then starred, up to 2,000.
Parts:
- changes `Screens` in `Web app`: says you're offline above the saved items
- changes `Store` in `Feedling program`: keeps up to 2,000 items to read offline, unread newest first, then starred
Arrows:
- changes (l) `Subscriptions` -> `Store`: new items kept up to 2,000, unread newest first, then starred

## Not in any milestone yet
- A2: Said: "Mobile version (2006), apps (2008, 2010)" (whiteboard, December 5th, 2026, owner, kept); settled by the tech design's Q4 (No: at this time it opens only in the browser on this computer)

## Defaults taken
- Reading comes first, then starring and Mark all read, then Settings, then feed tidying, then offline: nobody gave an order; each milestone adds to the daily read in the order you'd miss it.
- Offline comes last: what is saved offline is unread, then starred (A24), so stars must exist first.
- Until Milestone 3, items show newest first and a headline's Read article opens the whole article in the browser: reading it inside Feedling and the sort order arrive with the Settings choice (A13, A19).
- Until Milestone 4, a topic's feeds show Subscribe only: Preview arrives with A31.
- One feed comes with renaming and unsubscribing in Milestone 4: its screen holds the rename, Mark all read and the unsubscribe icon together (A26, A28).
