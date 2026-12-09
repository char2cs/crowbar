package ignore

import "strings"

const (
	negationMark = "!"
	rootMark     = "/"
	anyDepth     = "/**/"
)

func anchor(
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
	rooted := strings.HasPrefix(line, rootMark) || hasInnerSlash(line)
	line = strings.TrimPrefix(line, rootMark)
	if rooted {
		return negation + rootMark + rel + rootMark + line
	}
	return negation + rootMark + rel + anyDepth + line
}

func hasInnerSlash(line string) bool {
	return strings.Contains(strings.TrimSuffix(line, rootMark), rootMark)
}
