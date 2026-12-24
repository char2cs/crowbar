package match

import "strings"

const (
	globMarks  = `\*?[]{}`
	escapeMark = '\\'
)

func Literal(name string) string {
	if !strings.ContainsAny(name, globMarks) {
		return name
	}
	var escaped strings.Builder
	for _, r := range name {
		if strings.ContainsRune(globMarks, r) {
			escaped.WriteRune(escapeMark)
		}
		escaped.WriteRune(r)
	}
	return escaped.String()
}
