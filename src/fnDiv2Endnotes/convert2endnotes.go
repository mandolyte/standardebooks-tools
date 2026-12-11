package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func prompt(scanner *bufio.Scanner, message string) (string, error) {
	fmt.Print(message)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}
		return "", fmt.Errorf("unexpected end of input")
	}
	val := strings.TrimSpace(scanner.Text())
	if val == "" {
		return "", fmt.Errorf("input cannot be empty")
	}
	return val, nil
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	// 1. Prompt for input filename
	inputFile, err := prompt(scanner, "Enter input filename: ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input filename: %v\n", err)
		os.Exit(1)
	}

	// 2. Prompt for output filename
	outputFile, err := prompt(scanner, "Enter output filename: ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading output filename: %v\n", err)
		os.Exit(1)
	}

	// 3. Prompt for starting note number
	startNoteStr, err := prompt(scanner, "Enter starting note number: ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading starting note number: %v\n", err)
		os.Exit(1)
	}
	startNote, err := strconv.Atoi(startNoteStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid starting note number '%s': %v\n", startNoteStr, err)
		os.Exit(1)
	}

	// 4. Prompt for chapter number
	chapterNumStr, err := prompt(scanner, "Enter chapter number: ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading chapter number: %v\n", err)
		os.Exit(1)
	}
	chapterNum, err := strconv.Atoi(chapterNumStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid chapter number '%s': %v\n", chapterNumStr, err)
		os.Exit(1)
	}

	// Open input file
	inFile, err := os.Open(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening input file '%s': %v\n", inputFile, err)
		os.Exit(1)
	}
	defer inFile.Close()

	// Create output file
	outFile, err := os.Create(outputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output file '%s': %v\n", outputFile, err)
		os.Exit(1)
	}
	defer outFile.Close()

	writer := bufio.NewWriter(outFile)
	fileScanner := bufio.NewScanner(inFile)

	// Match the text/html after </a> and before </div>
	re := regexp.MustCompile(`<div\s+class="footnote">.*?<a\b[^>]*>.*?</a>\s*(.*?)\s*</div>`)

	currentNote := startNote
	for fileScanner.Scan() {
		line := strings.TrimSpace(fileScanner.Text())
		if line == "" {
			continue
		}

		matches := re.FindStringSubmatch(line)
		if len(matches) < 2 {
			continue
		}

		content := matches[1]

		output := fmt.Sprintf(
			"<li id=\"note-%d\">\n\t<p>%s <a href=\"chapter-%d.xhtml#noteref-%d\" epub:type=\"backlink\">↩</a></p>\n</li>\n",
			currentNote,
			content,
			chapterNum,
			currentNote,
		)

		if _, err := writer.WriteString(output); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing to output file: %v\n", err)
			os.Exit(1)
		}

		currentNote++
	}

	if err := fileScanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input file: %v\n", err)
		os.Exit(1)
	}

	if err := writer.Flush(); err != nil {
		fmt.Fprintf(os.Stderr, "Error flushing buffer: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Conversion completed successfully.")
}
