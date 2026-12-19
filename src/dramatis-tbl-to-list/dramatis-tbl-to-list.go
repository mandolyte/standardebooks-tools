package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// Cell captures the raw inner XML content of a <td> element so nested markup is preserved.
type Cell struct {
	InnerXML string `xml:",innerxml"`
}

// Row represents a <tr> element containing <td> elements.
type Row struct {
	Cells []Cell `xml:"td"`
}

// TableWrapper wraps the XML fragment so encoding/xml can parse multiple top-level <tr> tags.
type TableWrapper struct {
	Rows []Row `xml:"tr"`
}

var (
	curlyQuoteRegex = regexp.MustCompile(`“[^”]*”`)
	xmlTagRegex     = regexp.MustCompile(`<[^>]+>`)
)

func main() {
	inputData, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input.txt: %v\n", err)
		os.Exit(1)
	}

	// Wrap the XML fragment in a single root element for valid XML decoding
	var wrapped bytes.Buffer
	wrapped.WriteString("<root>")
	wrapped.Write(inputData)
	wrapped.WriteString("</root>")

	var table TableWrapper
	if err := xml.Unmarshal(wrapped.Bytes(), &table); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing XML: %v\n", err)
		os.Exit(1)
	}

	var outputLines []string
	for _, row := range table.Rows {
		if len(row.Cells) == 0 {
			continue
		}

		firstCell := strings.TrimSpace(row.Cells[0].InnerXML)
		var secondCell string
		if len(row.Cells) > 1 {
			secondCell = formatDescription(row.Cells[1].InnerXML)
		}

		if secondCell != "" {
			outputLines = append(outputLines, fmt.Sprintf("<li><p>%s: %s</p></li>", firstCell, secondCell))
		} else {
			outputLines = append(outputLines, fmt.Sprintf("<li><p>%s</p></li>", firstCell))
		}
	}

	outputContent := strings.Join(outputLines, "\n") + "\n"

	if err := os.WriteFile("output.txt", []byte(outputContent), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing output.txt: %v\n", err)
		os.Exit(1)
	}
}

// formatDescription removes trailing periods, replaces internal sentence periods with semicolons,
// and leaves XML tags and any content inside double curly quotes (“...”) untouched.
func formatDescription(raw string) string {
	clean := strings.TrimSpace(raw)
	if clean == "" {
		return ""
	}

	var protected []string
	mask := func(match string) string {
		idx := len(protected)
		protected = append(protected, match)
		return fmt.Sprintf("\x00MASK_%d\x00", idx)
	}

	// 1. Mask content inside double curly quotes (“...”) first so everything inside stays as-is
	work := curlyQuoteRegex.ReplaceAllStringFunc(clean, mask)

	// 2. Mask XML tags (<...>) so dots inside attributes are not replaced
	work = xmlTagRegex.ReplaceAllStringFunc(work, mask)

	// 3. Remove any trailing periods (and trailing spaces) at the end of the text
	work = strings.TrimRight(work, ". \t\r\n")

	// 4. Replace remaining periods with semicolons
	work = strings.ReplaceAll(work, ".", ";")

	// 5. Restore masked XML tags and curly-quoted strings in reverse order
	for i := len(protected) - 1; i >= 0; i-- {
		placeholder := fmt.Sprintf("\x00MASK_%d\x00", i)
		work = strings.ReplaceAll(work, placeholder, protected[i])
	}

	return work
}
