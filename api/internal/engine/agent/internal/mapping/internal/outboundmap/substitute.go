package outboundmap

import "strings"

const (
	placeholderOpen  = "{"
	placeholderClose = "}"
)

func Substitute(
	template string,
	values map[string]string,
) string {
	var out strings.Builder
	rest := template
	for {
		head, afterOpen, opened := strings.Cut(rest, placeholderOpen)
		out.WriteString(head)
		if !opened {
			return out.String()
		}
		name, tail, closed := strings.Cut(afterOpen, placeholderClose)
		if !closed {
			out.WriteString(placeholderOpen)
			out.WriteString(afterOpen)
			return out.String()
		}
		out.WriteString(values[name])
		rest = tail
	}
}
