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

	// Match <li ... id="note-<digits>" ...> regardless of attribute order
	liIDRe := regexp.MustCompile(`(<li\b[^>]*\bid="note-)\d+(")`)

	currentNum := 1
	count := 0

	updated := liIDRe.ReplaceAllFunc(data, func(match []byte) []byte {
		numStr := strconv.Itoa(currentNum)
		currentNum++
		count++
		return liIDRe.ReplaceAll(match, []byte("${1}"+numStr+"${2}"))
	})

	if err := os.WriteFile(filePath, updated, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Done. Renumbered %d endnote(s) from note-1 to note-%d.\n", count, count)
}