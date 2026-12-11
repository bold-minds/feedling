# Read all items

Shows: You open All items, scroll the headlines, and each one that scrolls out of view counts as read, so the unread counts fall.
Design: screens/all-items.html (2. All items, list view)

## Journey
Given you follow Marrow Garden Journal, The Slow Rail, Kettle & Crumb and Orbit Notes, When you open All items and scroll its headlines, Then each headline that scrolls out of view counts as read and the unread counts fall.

## Scenarios
1. Given you follow Marrow Garden Journal, The Slow Rail, Kettle & Crumb and Orbit Notes, When you open All items, Then every feed shows in one stream of headlines only, each with its feed name, its age and its headline, from "Saving bean seed for next spring" (Marrow Garden Journal, 1 hour ago) to "What to look for in the December sky" (Orbit Notes, 4 hours ago), and a headline longer than the line wraps onto several lines instead of being cut off. (A5, A7, A34)
2. Given each of the four feeds has 1 unread item, When you tap the hamburger menu at the right of the Feedling logo line, Then the menu opens with All items at the left showing 4, and Marrow Garden Journal, The Slow Rail, Kettle & Crumb and Orbit Notes each showing 1 beside them. (A38, A39, A6, A25)
3. Given All items shows "Saving bean seed for next spring" first, with All items at 4 and Marrow Garden Journal at 1 in the menu, When you scroll until that headline is out of view, Then it counts as read and the menu shows All items at 3 and no unread count left beside Marrow Garden Journal. (A11, A6, A25)
4. Given "Saving bean seed for next spring" has counted as read, When you close Feedling and open it again, Then it is still read and the menu still shows All items at 3. (A4)
5. Given you subscribed to Night Train Notes and it has no items yet, When you open All items, Then it shows no headlines for Night Train Notes and nothing else changes. (accepted P2, December 7th, 2026)
6. Given "Saving bean seed for next spring" has counted as read, When you scroll back up to it, Then it stays read and the unread counts do not change. (accepted P4, December 8th, 2026)

## Changelog
