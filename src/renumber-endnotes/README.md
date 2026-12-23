# README - Renumber Note References

This will renumber the endnote ids on the "li" elements:

```
<li id="note-1">
	<p>This chapter should be read with indulgence. In it Murasaki, still under the influence of her somewhat childish predecessors, writes in a manner which is a blend of the Court chronicle with the conventional fairytale. <a href="chapter-1.xhtml#noteref-1" epub:type="backlink">↩</a></p>
</li>
<li id="note-2">
	<p>Famous Emperor of the Tang dynasty in China; lived <abbr epub:type="se:era z3998:initialism">AD</abbr> 685⁠–⁠762. <a href="chapter-1.xhtml#noteref-2" epub:type="backlink">↩</a></p>
</li>
```

To run: `go run main.go chapter.xhtml 394`


## Specification

### Background

I have an endnotes file for an ebook with extension ".xhtml". Here is an example of two of the endnotes, which are captured as "li" elements:

<li id="note-1">
	<p>This chapter should be read with indulgence. In it Murasaki, still under the influence of her somewhat childish predecessors, writes in a manner which is a blend of the Court chronicle with the conventional fairytale. <a href="chapter-1.xhtml#noteref-1" epub:type="backlink">↩</a></p>
</li>
<li id="note-2">
	<p>Famous Emperor of the Tang dynasty in China; lived <abbr epub:type="se:era z3998:initialism">AD</abbr> 685⁠–⁠762. <a href="chapter-1.xhtml#noteref-2" epub:type="backlink">↩</a></p>
</li>
```

There are duplicate id numbers in the file, so simply renumber all the id numbers starting at "note-1" and incrementing by one.

### Requirements

Write a goland program that parses the XHTML file and renumbers the id attribute value for each "li" element.

In the "li" element, the id and the noteref numbers are related. In the examples above, "note-1" is the id for the "li" element and the noteref number in the href attribute of the enclosed "a" element is "noteref-1".

Similarly, a value of "note-55" in the "li" element  would have "noteref-55" in the "a" element.

- Input: the filename to renumber
- Output: the same XHTML file unmodified except for the new renumbered id values
