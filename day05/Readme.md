I built the logic for day 5, as well as a test for the full function. It ran without error but the output is way too big so something is wrong with the logic somewhere. I need to pause here
though and come back to it later so this note serves as a reminder. - UPDATE: The issue was I tried to reuse my value variable in my findAllNums function, I forgot that I did that to see if
it would work and as it turns out it does not.

Step 2 has a condition that my current logic cannot satisfy, even if I implemeted a recursive function to repeat it endlessly. New idea is to start with a slice that has   the value 0 in it. I then start a loop iterating over the slice applying each command to every value in the slice. Any time I get an output that's not in the slice I add
it to the slice. Any time I get a value with more than 4 digits I move to the next command. This should handle properly stopping at 4 characters, and it should prevent 
infinite loops that multiply or divide 0.

Idea worked, quick test with provided data from AoC passed!

One helper function wound up not being useful for step two but the applyCommand one worked out well. Testing it was also more practical, as the test for findAllNums was basically the same as the test for stepOne.
