I am interested in a golang program to do as specified below.

1. The program should prompt for the following:  
   1. An input filename  
   2. An output filename  
   3. An integer used as a starting number for a note  
   4. A second integer used as a chapter number.  
2. The input file contains lines of HTML fragments, where each fragment is a `li` element.  
3. The output file will convert each of these `li` elements to a new `li` with some content.

The attached file is an example of the HTML `div` fragments. Each line looks like this:

```html  
					<li id="Footnote21"><a class="fnanchor pginternal" href="#FNanchor21" role="doc-backlink">21</a> Genji had promised in due course to marry the child to the Heir Apparent, son of the Emperor Ryōzen.</li> 
```

Each line is an `li` element. The opening `li` element is followed by an `a` element. The `a` element closes and the content of interest is found. In this case the text `Genji had promised in due course to marry the child to the Heir Apparent, son of the Emperor Ryōzen..` is of interest.

The should convert this `li` to this this structure:

```html  
<li id="note-205">  
	<p>Genji had promised in due course to marry the child to the Heir Apparent, son of the Emperor Ryōzen. <a href="chapter-11.xhtml#noteref-205" epub:type="backlink">↩</a></p>  
</li>  
```

Here is a more complex example where the `li` element on the input contains a `div` elements (which has poetry inside it).

```html
					<li id="Footnote145">
						<a class="fnanchor pginternal" href="#FNanchor145" role="doc-backlink">145</a>
						<div class="poetry-container">
							<div class="poetry">
								<div class="stanza0">
									<div class="indent0 verse">“With a thread of green from the willow-tree⁠—Ohé!</div>
									<div class="indent0 verse">The nightingale has stitched himself a hat⁠—Ohé!</div>
									<div class="indent0 verse">A hat of plum-blossom, they say⁠—Ohé!”</div>
								</div>
							</div>
						</div>
					</li>
```

This one should be converted to:

```html
<li id="note-205">  
	<a href="chapter-11.xhtml#noteref-205" epub:type="backlink">↩</a> 
		<div class="poetry-container">
			<div class="poetry">
				<div class="stanza0">
					<div class="indent0 verse">“With a thread of green from the willow-tree⁠—Ohé!</div>
					<div class="indent0 verse">The nightingale has stitched himself a hat⁠—Ohé!</div>
					<div class="indent0 verse">A hat of plum-blossom, they say⁠—Ohé!”</div>
				</div>
			</div>
		</div>
</li>  
```


Where the "205" is the starting note number provided. The "11" is the chapter number provided. The text of interest goes after the opening paragraph element. This text is followed by the new `a` element and close of the paragraph.

This golang program should run on the command using `go run fnUl2Endnotes`. And it should exit with an error message if any of the arguments are not provided.
