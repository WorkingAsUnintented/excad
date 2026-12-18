package analysis

import (
	"encoding/json"
	"strconv"
	"strings"
)

const jsonPrefix = "JSON /"

var escapeKey = strings.NewReplacer("~", "~0", "/", "~1")
var unescapeKey = strings.NewReplacer("~1", "/", "~0", "~")

// JSONField finds the JSON Pointer of a scalar in the indented source. A
// token walk preserves the original member order and individual array indices.
func JSONField(lines []string, row int) (Dimension, bool) {
	if row < 0 || row >= len(lines) {
		return "", false
	}
	start := 0
	for _, line := range lines[:row] {
		start += len(line) + 1
	}
	end := int64(start + len(lines[row]))
	dec := json.NewDecoder(strings.NewReader(strings.Join(lines, "\n")))
	dec.UseNumber()
	var visit func(string) (Dimension, bool)
	visit = func(path string) (Dimension, bool) {
		v, err := dec.Token()
		if err != nil || dec.InputOffset() > end {
			return "", false
		}
		switch v {
		case json.Delim('{'):
			for dec.More() {
				key, err := dec.Token()
				if err != nil {
					return "", false
				}
				if d, ok := visit(path + "/" + escapeKey.Replace(key.(string))); ok || dec.InputOffset() >= end {
					return d, ok
				}
			}
		case json.Delim('['):
			for i := 0; dec.More(); i++ {
				if d, ok := visit(path + "/" + strconv.Itoa(i)); ok || dec.InputOffset() >= end {
					return d, ok
				}
			}
		default:
			if dec.InputOffset() > int64(start) && path != "" {
				return Dimension("JSON " + path), true
			}
			return "", false
		}
		dec.Token()
		return "", false
	}
	return visit("")
}

// Keep JSON strings quoted so that null, "null" and a missing key stay distinct.
func jsonValue(raw, pointer string) string {
	var v any
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	if dec.Decode(&v) != nil {
		return ""
	}
	for _, token := range strings.Split(pointer, "/") {
		switch node := v.(type) {
		case map[string]any:
			var ok bool
			v, ok = node[unescapeKey.Replace(token)]
			if !ok {
				return ""
			}
		case []any:
			idx, err := strconv.Atoi(token)
			if err != nil || idx < 0 || idx >= len(node) {
				return ""
			}
			v = node[idx]
		default:
			return ""
		}
	}
	val, _ := json.Marshal(v)
	return string(val)
}
