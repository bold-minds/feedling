# Open a headline

Shows: You tap a headline to open it in place with its summary, and Read article opens the whole article.
Design: screens/opened.html (9. Opened item)

## Journey
Given All items shows "Saving bean seed for next spring" from Marrow Garden Journal, When you tap it and then tap Read article, Then it opens in place with its summary and Read article, and the whole article opens.

## Scenarios
1. Given All items lists "Saving bean seed for next spring" from Marrow Garden Journal, When you tap that headline, Then it opens in place and shows its summary, "Leave the best few pods on the plant until they rattle when you shake them...", with Read article, while the other headlines stay headlines only, and summary text longer than the line wraps onto several lines instead of being cut off. (A9, A7, A34)
2. Given "Saving bean seed for next spring" is open, When you tap Read article, Then the whole article opens in a new browser tab. (A9)
3. Given "Saving bean seed for next spring" is open, When you tap that headline again, Then it closes back to its headline. (accepted P3, December 8th, 2026)
4. Given "Saving bean seed for next spring" is open, When you tap "The night train to the coast is back", Then "Saving bean seed for next spring" closes back to its headline and "The night train to the coast is back" opens. (accepted P5, December 8th, 2026)

## Changelog
