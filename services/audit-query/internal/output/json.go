package output

import (
	"encoding/json"
	"io"
)

// WriteJSON writes rows as JSON array to w. Each row is a map[string]interface{}.
func WriteJSON(w io.Writer, columns []string, rows [][]interface{}) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	list := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		m := make(map[string]interface{}, len(columns))
		for i, col := range columns {
			if i < len(row) {
				m[col] = row[i]
			}
		}
		list = append(list, m)
	}
	return enc.Encode(list)
}
