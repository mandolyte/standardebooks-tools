# README - Renumber Note References

This will renumber this:

```
<a href="endnotes.xhtml#note-393" id="noteref-393" epub:type="noteref">393</a>
```

given a starting number of 394, to be this:

```
<a href="endnotes.xhtml#note-394" id="noteref-394" epub:type="noteref">394</a>
```

And will number all subsequent cases, incrementing by one.

To run: `go run main.go chapter.xhtml 394`


## Specification

### Background

I have an ebook file with extension ".xhtml". It has anchors to endnotes that are numbered incorrectly. The first one should link to note 394, not 393.

For example, currently it is this:

```
<a href="endnotes.xhtml#note-393" id="noteref-393" epub:type="noteref">393</a>
```

but should be this:

```
<a href="endnotes.xhtml#note-394" id="noteref-394" epub:type="noteref">394</a>
```

### Requirements

Write a goland program that parses the XHTML file, renumbering them beginning with a command line argument provided and incrementing all the others in the file by one.

- Input: a single number to be used as a starting note number
- Output: the same XHTML file unmodified except for the new renumbered links
