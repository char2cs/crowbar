package message

import "strings"

func ReplyID(turnID string) string { return "final-" + turnID }

func Related(
	a,
	b string,
) bool {
	return strings.HasPrefix(a, b) || strings.HasPrefix(b, a)
}
