I am interested in a golang program to do as specified below.

1. The program should prompt for the following:  
   1. An input filename  
   2. An output filename  
   3. An integer used as a starting number for a note  
   4. A second integer used as a chapter number.  
2. The input file contains lines of HTML fragments, where each fragment is a `div` element.  
3. The output file will convert each of these `div` elements to an `li` with some content.

The attached file is an example of the HTML `div` fragments. Each line looks like this:

```html  
<div class="footnote"><a class="fnanchor pginternal" href="#FNanchor_XII_1" id="Footnote_XII_1">1</a> Fujitsubo.</div>  
```

Each line is a `div` element. The opening `div` element is followed by an `a` element. The `a` element closes and the content of interest is found. In this case the text `Fujutsubo.` is of interest.

The should be converted this `div` to this this structure:

```html  
<li id="note-205">  
	<p>Fujitsubo. <a href="chapter-11.xhtml#noteref-205" epub:type="backlink">↩</a></p>  
</li>  
```

Where the "205" is the starting note number provided. The "11" is the chapter number provided. The text of interest goes after the opening paragraph element. This text is followed by the new `a` element and close of the paragraph.

Here is another example. The input line is:

```html  
<div class="footnote"><a class="fnanchor pginternal" href="#FNanchor_XII_2" id="Footnote_XII_2">2</a> </div>  
```

The output should be:

```html  
<li id="note-206">  
	<p>The dead Aoi, Genji’s first wife. <a href="chapter-11.xhtml#noteref-206" epub:type="backlink">↩</a></p>  
</li>  
```

This golang program should run on the command using `go run convert2endnote`. And it should exit with an error message if any of the arguments are not provided.
