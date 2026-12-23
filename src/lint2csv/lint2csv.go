package main

import (
	"bufio"
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ParseUnicodeTable reads a UTF-8 box-drawn table and returns a slice of rows:
// [Code, Severity, File, Line, Message] with empty cell propagation.
func ParseUnicodeTable(r io.Reader) ([][]string, error) {
	scanner := bufio.NewScanner(r)
	var rows [][]string
	var blockLines []string
	isHeader := true

	// State carried forward from previous rows
	var lastCode, lastSeverity, lastFile string

	flushBlock := func(lines []string) {
		if len(lines) == 0 {
			return
		}

		// Split line into cells along all vertical box boundaries and vertical joints
		splitCols := func(line string) []string {
			return strings.FieldsFunc(line, func(r rune) bool {
				switch r {
				case '│', '┃', '|', '├', '┤', '┏', '┓', '┗', '┛', '┬', '┴', '┼', '┡', '╇', '┩', '┢', '┪':
					return true
				default:
					return false
				}
			})
		}

		firstParts := splitCols(lines[0])
		numCols := len(firstParts)
		if numCols < 4 {
			return
		}

		// Accumulate lines for each column
		colLines := make([][]string, numCols)
		for _, line := range lines {
			parts := splitCols(line)
			for col := 0; col < numCols; col++ {
				if col < len(parts) {
					colLines[col] = append(colLines[col], parts[col])
				} else {
					colLines[col] = append(colLines[col], "")
				}
			}
		}

		// --- Process Header Row ---
		if isHeader {
			isHeader = false
			rows = append(rows, []string{"Code", "Severity", "File", "Line", "Message"})
			return
		}

		// --- Process Data Rows ---
		// 1. Code & Severity (strips any accidental border runes before checking empty)
		code := cleanCellContent(joinLines(colLines[0], false))
		severity := cleanCellContent(joinLines(colLines[1], false))

		if code == "" {
			code = lastCode
		} else {
			lastCode = code
		}

		if severity == "" {
			severity = lastSeverity
		} else {
			lastSeverity = severity
		}

		// 2. Separate Column 3 into File and Line
		fileName, lineNum := extractFileAndLine(colLines[2])
		fileName = cleanCellContent(fileName)
		lineNum = cleanCellContent(lineNum)

		if fileName == "" {
			fileName = lastFile
		} else {
			lastFile = fileName
		}

		// 3. Message (Preserves inner indentation for XML/code blocks)
		message := cleanCellContent(joinLines(colLines[3], true))

		// Discard purely empty rows
		if code == "" && severity == "" && fileName == "" && lineNum == "" && message == "" {
			return
		}

		rows = append(rows, []string{code, severity, fileName, lineNum, message})
	}

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		// If this is a horizontal divider/boundary line, flush any accumulated row block
		if isHorizontalBorder(trimmed) {
			if len(blockLines) > 0 {
				flushBlock(blockLines)
				blockLines = nil
			}
			continue
		}

		blockLines = append(blockLines, line)
	}

	if len(blockLines) > 0 {
		flushBlock(blockLines)
	}

	return rows, scanner.Err()
}

// FilterByCode keeps the header row (index 0) and only data rows whose Code
// (column 0) matches targetCode. If targetCode is empty, all rows are returned.
func FilterByCode(rows [][]string, targetCode string) [][]string {
	if targetCode == "" || len(rows) <= 1 {
		return rows
	}

	filtered := [][]string{rows[0]}
	for _, row := range rows[1:] {
		if row[0] == targetCode {
			filtered = append(filtered, row)
		}
	}
	return filtered
}

// SortRows sorts data rows (leaving the header row at index 0) by:
// 1. Code (column 0)
// 2. File name length, then lexical value (column 2)
// 3. Line number (column 3, sorted numerically)
func SortRows(rows [][]string) {
	if len(rows) <= 2 {
		return
	}

	data := rows[1:]
	sort.SliceStable(data, func(i, j int) bool {
		// 1. Code (col 0)
		if data[i][0] != data[j][0] {
			return data[i][0] < data[j][0]
		}
		// 2. File name (col 2): length first, then lexical value
		if len(data[i][2]) != len(data[j][2]) {
			return len(data[i][2]) < len(data[j][2])
		}
		if data[i][2] != data[j][2] {
			return data[i][2] < data[j][2]
		}
		// 3. Line number (col 3) - numeric comparison
		return parseLineNumber(data[i][3]) < parseLineNumber(data[j][3])
	})
}

// parseLineNumber extracts the numeric value from strings like "Line 10".
// Empty or non-numeric entries return -1 so they sort before numbered lines.
func parseLineNumber(s string) int {
	s = strings.TrimSpace(strings.TrimPrefix(s, "Line"))
	if s == "" {
		return -1
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return -1
	}
	return n
}

// WriteCSV writes parsed rows to an io.Writer in RFC 4180 CSV format.
func WriteCSV(rows [][]string, w io.Writer) error {
	csvWriter := csv.NewWriter(w)
	if err := csvWriter.WriteAll(rows); err != nil {
		return err
	}
	return csvWriter.Error()
}

// WriteMarkdownTable writes parsed rows to an io.Writer as a GitHub-Flavored Markdown table.
func WriteMarkdownTable(rows [][]string, w io.Writer) error {
	if len(rows) == 0 {
		return nil
	}

	bw := bufio.NewWriter(w)

	writeRow := func(row []string) error {
		escaped := make([]string, len(row))
		for i, cell := range row {
			escaped[i] = escapeMarkdownCell(cell)
		}
		_, err := fmt.Fprintf(bw, "| %s |\n", strings.Join(escaped, " | "))
		return err
	}

	// Header row
	if err := writeRow(rows[0]); err != nil {
		return err
	}

	// Separator row
	sep := make([]string, len(rows[0]))
	for i := range sep {
		sep[i] = "---"
	}
	if _, err := fmt.Fprintf(bw, "| %s |\n", strings.Join(sep, " | ")); err != nil {
		return err
	}

	// Data rows
	for _, row := range rows[1:] {
		if err := writeRow(row); err != nil {
			return err
		}
	}

	return bw.Flush()
}

// escapeMarkdownCell escapes pipes and converts newlines to <br> so multi-line
// cells stay inside a single Markdown table row.
func escapeMarkdownCell(s string) string {
	s = strings.ReplaceAll(s, "|", `\|`)
	s = strings.ReplaceAll(s, "\r\n", "<br>")
	s = strings.ReplaceAll(s, "\n", "<br>")
	return s
}

// cleanCellContent trims whitespace and removes residual box-drawing characters.
func cleanCellContent(s string) string {
	borderRunes := "┏┳┓┗┻┛├┼┤┡╇┩━─-+|│┃└┴┘┌┬┐"
	return strings.TrimFunc(s, func(r rune) bool {
		return strings.ContainsRune(borderRunes, r) || r == ' ' || r == '\t' || r == '\r' || r == '\n'
	})
}

// extractFileAndLine separates left-aligned filenames from right-aligned "Line X" indicators.
func extractFileAndLine(rawLines []string) (file string, line string) {
	for _, raw := range rawLines {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}

		// Check if right-aligned: significant leading whitespace before "Line ..."
		leadingSpaces := len(raw) - len(strings.TrimLeft(raw, " "))
		if leadingSpaces > 5 && strings.HasPrefix(trimmed, "Line") {
			line = trimmed
		} else {
			file = trimmed
		}
	}
	return file, line
}

// joinLines cleans and joins multiple lines within a single cell block.
func joinLines(lines []string, detectIndent bool) string {
	hasIndentation := false
	if detectIndent {
		for _, l := range lines {
			trimmedRight := strings.TrimRight(l, " \t\r\n")
			if strings.HasPrefix(trimmedRight, "  ") || strings.HasPrefix(trimmedRight, "\t") {
				hasIndentation = true
				break
			}
		}
	}

	var cleaned []string
	for _, l := range lines {
		if hasIndentation {
			l = strings.TrimRight(l, " \t\r\n")
		} else {
			l = strings.TrimSpace(l)
		}

		if l != "" {
			cleaned = append(cleaned, l)
		}
	}

	if hasIndentation {
		return strings.Join(cleaned, "\n")
	}
	return strings.Join(cleaned, " ")
}

// isHorizontalBorder checks if a line consists only of border/divider runes.
func isHorizontalBorder(s string) bool {
	borderRunes := "┏┳┓┗┻┛├┼┤┡╇┩━─-+│┃└┴┘┌┬┐"
	nonBorderCount := 0
	for _, r := range s {
		if !strings.ContainsRune(borderRunes, r) && r != ' ' {
			nonBorderCount++
		}
	}
	return nonBorderCount == 0 && utf8.RuneCountInString(s) > 1
}

func main() {
	codeFilter := flag.String("code", "", "Optional code value from column 1 to filter rows by")
	flag.Parse()

	// Also allow passing the code as a positional argument (e.g., `go run . m-045`)
	if *codeFilter == "" && flag.NArg() > 0 {
		*codeFilter = flag.Arg(0)
	}

	inFile, err := os.Open("lint.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening input: %v\n", err)
		return
	}
	defer inFile.Close()

	rows, err := ParseUnicodeTable(inFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Parsing failed: %v\n", err)
		return
	}

	// Filter rows by optional code argument before sorting and writing
	rows = FilterByCode(rows, strings.TrimSpace(*codeFilter))

	// Sort data rows in place before writing either output format
	SortRows(rows)

	// Write CSV output
	csvFile, err := os.Create("lint.csv")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating lint.csv: %v\n", err)
		return
	}
	defer csvFile.Close()

	if err := WriteCSV(rows, csvFile); err != nil {
		fmt.Fprintf(os.Stderr, "CSV conversion failed: %v\n", err)
		return
	}

	// Write Markdown output
	mdFile, err := os.Create("lint.md")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating lint.md: %v\n", err)
		return
	}
	defer mdFile.Close()

	if err := WriteMarkdownTable(rows, mdFile); err != nil {
		fmt.Fprintf(os.Stderr, "Markdown conversion failed: %v\n", err)
		return
	}
}