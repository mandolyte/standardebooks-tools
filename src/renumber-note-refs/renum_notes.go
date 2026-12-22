package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s <file.xhtml> <start_number>\n", os.Args[0])
		os.Exit(1)
	}

	filePath := os.Args[1]
	startNum, err := strconv.Atoi(os.Args[2])
	if err != nil || startNum < 1 {
		fmt.Fprintf(os.Stderr, "Error: start_number must be a positive integer, got %q\n", os.Args[2])
		os.Exit(1)
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	// Match <a ...> tags that contain epub:type="noteref"
	anchorRe := regexp.MustCompile(`<a\b[^>]*\bepub:type="noteref"[^>]*>\d+</a>`)
	hrefRe := regexp.MustCompile(`(#note-)\d+`)
	idRe := regexp.MustCompile(`(id="noteref-)\d+(")`)
	textRe := regexp.MustCompile(`(>\s*)\d+(\s*</a>)`)

	currentNum := startNum
	count := 0

	updated := anchorRe.ReplaceAllFunc(data, func(match []byte) []byte {
		numStr := strconv.Itoa(currentNum)
		currentNum++
		count++

		res := hrefRe.ReplaceAll(match, []byte("${1}"+numStr))
		res = idRe.ReplaceAll(res, []byte("${1}"+numStr+"${2}"))
		res = textRe.ReplaceAll(res, []byte("${1}"+numStr+"${2}"))
		return res
	})

	if err := os.WriteFile(filePath, updated, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Done. Renumbered %d endnote link(s) starting at %d (ended at %d).\n", count, startNum, currentNum-1)
}