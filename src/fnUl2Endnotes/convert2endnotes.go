package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// Regex to capture individual <li>...</li> blocks across single or multiple lines
var liBlockRegex = regexp.MustCompile(`(?s)<li\b[^>]*>(.*?)</li>`)

// Regex to find and strip the leading anchor tag <a ...>...</a>
var anchorRegex = regexp.MustCompile(`(?s)^\s*<a\b[^>]*>.*?</a>\s*`)

func prompt(reader *bufio.Reader, text string) string {
	fmt.Print(text)
	input, err := reader.ReadString('\n')
	if err != nil && len(input) == 0 {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}
	return strings.TrimSpace(input)
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	// 1. Prompt for inputs
	inputFilename := prompt(reader, "Enter input filename: ")
	if inputFilename == "" {
		fmt.Fprintln(os.Stderr, "Error: input filename is required.")
		os.Exit(1)
	}

	outputFilename := prompt(reader, "Enter output filename: ")
	if outputFilename == "" {
		fmt.Fprintln(os.Stderr, "Error: output filename is required.")
		os.Exit(1)
	}

	startNumStr := prompt(reader, "Enter starting note number: ")
	if startNumStr == "" {
		fmt.Fprintln(os.Stderr, "Error: starting note number is required.")
		os.Exit(1)
	}
	startNum, err := strconv.Atoi(startNumStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: starting note number must be an integer: %v\n", err)
		os.Exit(1)
	}

	chapterNumStr := prompt(reader, "Enter chapter number: ")
	if chapterNumStr == "" {
		fmt.Fprintln(os.Stderr, "Error: chapter number is required.")
		os.Exit(1)
	}
	chapterNum, err := strconv.Atoi(chapterNumStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: chapter number must be an integer: %v\n", err)
		os.Exit(1)
	}

	// 2. Read input file
	inputFile, err := os.Open(inputFilename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening input file: %v\n", err)
		os.Exit(1)
	}
	defer inputFile.Close()

	contentBytes, err := io.ReadAll(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input file: %v\n", err)
		os.Exit(1)
	}

	// 3. Create output file
	outputFile, err := os.Create(outputFilename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
		os.Exit(1)
	}
	defer outputFile.Close()

	writer := bufio.NewWriter(outputFile)

	// 4. Process each <li>...</li> block
	matches := liBlockRegex.FindAllStringSubmatch(string(contentBytes), -1)
	currentNoteNum := startNum

	for _, match := range matches {
		inner := match[1]

		// Strip the original anchor link
		body := anchorRegex.ReplaceAllString(inner, "")
		trimmedBody := strings.TrimSpace(body)

		var output string

		// If the content starts with an HTML block element (e.g., <div)
		if strings.HasPrefix(trimmedBody, "<div") {
			output = fmt.Sprintf(
				"<li id=\"note-%d\">\n\t<a href=\"chapter-%d.xhtml#noteref-%d\" epub:type=\"backlink\">↩</a>\n%s\n</li>\n",
				currentNoteNum,
				chapterNum,
				currentNoteNum,
				strings.TrimRight(body, "\r\n"),
			)
		} else {
			// Plain prose note: wrap inside <p>...</p> with the backlink inside
			output = fmt.Sprintf(
				"<li id=\"note-%d\">\n\t<p>%s <a href=\"chapter-%d.xhtml#noteref-%d\" epub:type=\"backlink\">↩</a></p>\n</li>\n",
				currentNoteNum,
				trimmedBody,
				chapterNum,
				currentNoteNum,
			)
		}

		if _, err := writer.WriteString(output); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing to output file: %v\n", err)
			os.Exit(1)
		}

		currentNoteNum++
	}

	if err := writer.Flush(); err != nil {
		fmt.Fprintf(os.Stderr, "Error flushing output buffer: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully converted %d note(s) into %s\n", currentNoteNum-startNum, outputFilename)
}
