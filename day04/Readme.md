Initial idea for solving part one involves use of remainder division to identify the pattern of repitition for each character. I do not yet have the logic fully
worked out but I've used modulo operations to count patterns in the past with inputs of an unknown length so this feels like a good path to chase first.

Also trying to focus on some of the takeaways from day03, such as adjusting my main file to only read my input data once and minimizing duplicity of the codebase where I can

I fell down a rabbit hole trying to make the modulo logic work and stumbled upon a way to do it that was different from my original idea but one I like a lot. 
I originally thought I'd have to keep track of the letters and their respective indexes but that turned out not to be the case, instead I just iterate over every possible length the pattern could be, starting at 1 and use that as the divisor in my modulo logic. That gives me the comparitive values I need to identify if there's a conflict with the pattern and to subsequently skip to the next length. 

After reading the second part of the puzzle for day 4 I shouldn't have to change my code at all. Once I build the string appropriately I can put it in a slice and pass that to the same function to get the new value.

I was right and that worked, but as I typed it out it made me wonder if it wouldn't technically be more efficient to build that logic into the step one code 
because within step one's code I'm looping over the same data. 
I would anticipate that making the code faster, though the code would have to store a second copy of the data in a different variable to then iterate over since 
you can't start trying to identify that answer until you have the full barcode. That is the case with my solution anyway, A solution that can progressively build 
a pattern as it iterates over the letters of the barcode is the only way to do that without having the entire barcode before you start, but I'm not entirely sure 
how that would work and in the case of efficiency an entire redesign of my function is optimizing for speed at the cost of dev time, which might not be the thing 
worth optimizing. It's not in this case and my input size isn't big enough to get a meaningful performance gain so it's time to move on. 

Lots of comments to explain the code. I don't know if there's a "too many" or "this is overkill" in the case of comments like that but if nothing else it'll help me 
remember what's what if/when I revisit this code. 

I just noticed that my IDE is telling me using += to build long strings is inefficient and that I should be using strings.Builder for memory efficiency. I think I'll 
implement that right now, it seems like a habit I should build for the future.

That was simple enough. And it makes sense that += would be a memory problem for something immutable like a string, just not something I had really thought about. 

I believe I have made a good improvement when it comes to reducing duplicity of my code. On past days I've bascially copied an entire function to alter it slightly and 
maintain my separate step one output, and in this case I think the only duplication is looping through the input data to build the long barcode, which as my blob above discusses is necessary for the way my logic works.
