package match

import (
	"strings"
)

const (
	negationMark = "!"
	RootMark     = "/"
	anyDepth     = "/**/"
)

func Anchor(
	rel string,
	line string,
) string {
	if rel == "" {
		return line
	}
	negation := ""
	if strings.HasPrefix(line, negationMark) {
		negation = negationMark
		line = strings.TrimPrefix(line, negationMark)
	}
	rooted := strings.HasPrefix(line, RootMark) || hasInnerSlash(line)
	line = strings.TrimPrefix(line, RootMark)
	if rooted {
		return negation + RootMark + rel + RootMark + line
	}
	return negation + RootMark + rel + anyDepth + line
}

func hasInnerSlash(line string) bool {
	return strings.Contains(strings.TrimSuffix(line, RootMark), RootMark)
}
