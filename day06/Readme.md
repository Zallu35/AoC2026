Initial thoughts about the problem: Length of sides must be odd in order to have only one central number, uncertain if this is significant though. Could maybe try to
  identify the center of one edge and move up from there? The connections are not ordered though so how do I ID the correct path? Corners have 2 links, edges have 3 links
  everything else will have 4. I could probably build just one corner of the square instead of the entire thing, the opposite corner of the square I'd make would be the 
  center of the larger square. If I find the length of one edge I know my boundry, I think I still have to link the entire quarter square though. I wonder if this will
  make solving the second part harder though. Thinnking about making some kind of helper function to find adjacent lights or something, I can count a chain of lights
  to a certain length and look for matches in the links for that position. Wait or maybe I don't even have to build the entire quarter square. I define one edge and find
  the center point. One light is not on that edge so that's moving in the direction of the center. I find the next central direction light by looking at the links of the 
  links on the new light I'm looking at and figure out which one doesn't have a link on the edge. I can also record the links of the edge linked lights to have a new 
  "edge" to look for. That's building the smallest amount of the square while finding the central point I believe.

Looking at step two of this problem has me considering changing my map to use a struct instead of a slice so I can store coordinates in it. I don't see a way to complete
  this without buildling the entire grid. Technically I could hard code a stop into a loop for my specific variable but I have been building these in such a way that they 
  could work with any input data set because it seems like better practice. My goal with step one was to try to build as little of the grid as possible to try to be more
  efficient but that isn't going to translate super well in this case I don't think. I could make the input values and the target coordinate constants that get passed
  to step two as arguments, and then code in a hard stop to maybe not build the entire grid, but I'm not sure how much that'll actually save me, or if not building the
  grid completely is actually beneficial. I might be able to reuse my find center logic here, or maybe this time I'll have step two build off step one in main and refactor
  step one a little bit to fill in some of the coordinate data if it can. Otherwise I'm rerunning my input parsing and map building code which I've been looking to avoid.

Came up with a new plan, going to define the given coordinates as constants, make all 4 edges, use the given coordinates to identify which edge is on which side and then
  work backwards from the light ID I need to find the coordinates for to two edges and use those distances to define the coordinates.

Noticed a problem with new plan... The input size gives me a 41x41 grid and all 3 coordinates have a point above 41 which means the grid is shifted off 0,0 and I'll have
  to use the given coordinates to figure out the shift... This sucks because I was already feeling iffy about the step two code, it's harder to follow and keep straight
  and now I have to add more to it. Back to the drawing board with ways to calculate the position shift, hopefully I can do it without building the entire grid as that's
  been my objective the whole time, to solve these puzzles without building the entire grid. Maybe I can use my move to edge function to ID my axis zeros, that sounds 
  like it should work.

After attempting to make more progress on the logic for orienting the edges and finding the x and y shift values I've decided to pause working on this code. Spending my 
  currently limited time coming back to the same problem just to find another wall or reason my idea isn't going to work has become discouraging enough that I need to
  take a break from the problem and work on something else for a while. Part one still works, including the helper function I made to reuse the edge building code, 
  though I forgot to make a test for it. I didn't make tests for the other two helper functions either so I'll have to do that when I return to the problem provided I 
  don't scrap all of part 2 and start over. Currently day06 won't compile because of a bunch of unused variables but I did test step one after making the edge building
  helper so I know that works.
