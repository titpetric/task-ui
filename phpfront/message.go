package phpfront

import (
	"strconv"
	"strings"

	"github.com/titpetric/phpscript/modelutil"

	"github.com/titpetric/task-ui/internal/markdown"
)

// Message renders a note's text as markdown with hard breaks, @name marked and raw HTML escaped.
func Message(text, prefix string, link []string) string {
	return markdown.Message(text, prefix, link)
}

// names reads a PHP array of strings, whatever spelling of a list it holds.
func names(list any) []string {
	size, _ := modelutil.LenValues(list)
	out := make([]string, 0, size)
	modelutil.RangeValues(list, func(_, value any) bool {
		if name, ok := value.(string); ok && strings.TrimSpace(name) != "" {
			out = append(out, name)
		}
		return true
	})
	return out
}

// fields reads a PHP array as a map, a list index keyed as its decimal.
func fields(array any) map[string]any {
	size, _ := modelutil.LenValues(array)
	out := make(map[string]any, size)
	modelutil.RangeValues(array, func(key, value any) bool {
		switch k := key.(type) {
		case string:
			out[k] = value
		case int:
			out[strconv.Itoa(k)] = value
		case int64:
			out[strconv.FormatInt(k, 10)] = value
		}
		return true
	})
	return out
}

// pairs reads a PHP array as a map of strings, dropping a value of any other type.
func pairs(array any) map[string]string {
	out := make(map[string]string)
	for key, value := range fields(array) {
		if text, ok := value.(string); ok {
			out[key] = text
		}
	}
	return out
}
