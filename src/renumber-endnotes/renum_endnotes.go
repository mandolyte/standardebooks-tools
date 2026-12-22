package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <endnotes.xhtml>\n", os.Args[0])
		os.Exit(1)
	}

	filePath := os.Args[1]

	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	// Match each <li ... id="note-<digits>" ...>...</li> block across multiple lines
	liBlockRe := regexp.MustCompile(`(?s)<li\b[^>]*\bid="note-\d+"[^>]*>.*?</li>`)
	// Anchor to ^ so only the opening <li> tag of the block is modified
	liIDRe := regexp.MustCompile(`^(<li\b[^>]*\bid="note-)\d+(")`)
	// Match any <a> tag containing epub:type="backlink" regardless of attribute order
	backlinkAnchorRe := regexp.MustCompile(`<a\b[^>]*\bepub:type="backlink"[^>]*>`)
	noterefRe := regexp.MustCompile(`(#noteref-)\d+`)

	currentNum := 1
	count := 0

	updated := liBlockRe.ReplaceAllFunc(data, func(block []byte) []byte {
		numStr := strconv.Itoa(currentNum)
		currentNum++
		count++

		res := liIDRe.ReplaceAll(block, []byte("${1}"+numStr+"${2}"))
		res = backlinkAnchorRe.ReplaceAllFunc(res, func(anchor []byte) []byte {
			return noterefRe.ReplaceAll(anchor, []byte("${1}"+numStr))
		})
		return res
	})

	if err := os.WriteFile(filePath, updated, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Done. Renumbered %d endnote(s) and their backlinks from 1 to %d.\n", count, count)
}