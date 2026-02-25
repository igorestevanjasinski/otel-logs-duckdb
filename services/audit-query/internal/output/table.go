package output

import (
	"fmt"
	"io"
	"strings"
)

// WriteTable writes rows as a simple ASCII table to w.
func WriteTable(w io.Writer, columns []string, rows [][]interface{}) {
	if len(columns) == 0 {
		return
	}
	widths := make([]int, len(columns))
	for i, c := range columns {
		widths[i] = len(c)
	}
	for _, row := range rows {
		for i, v := range row {
			if i >= len(widths) {
				break
			}
			s := fmt.Sprint(v)
			if len(s) > widths[i] {
				widths[i] = min(len(s), 60)
			}
		}
	}
	fmt.Fprint(w, "|")
	for i, c := range columns {
		fmt.Fprintf(w, " %-*s |", widths[i], truncate(c, widths[i]))
	}
	fmt.Fprintln(w)
	fmt.Fprint(w, "|")
	for _, wd := range widths {
		fmt.Fprintf(w, " %-*s |", wd, strings.Repeat("-", wd))
	}
	fmt.Fprintln(w)
	for _, row := range rows {
		fmt.Fprint(w, "|")
		for i, wd := range widths {
			s := ""
			if i < len(row) {
				s = truncate(fmt.Sprint(row[i]), wd)
			}
			fmt.Fprintf(w, " %-*s |", wd, s)
		}
		fmt.Fprintln(w)
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max <= 3 {
		return s[:max]
	}
	return s[:max-3] + "..."
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
