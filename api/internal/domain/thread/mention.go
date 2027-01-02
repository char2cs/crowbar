package thread

import (
	"regexp"
	"slices"
)

const (
	mentionPattern = "(?s)```.*?(?:```|\\z)|`[^`]*`|\\\\.|" +
		`(!?)\[(?:\\.|[^\\\]\n])+\]\(chats/([A-Za-z0-9_-]+)\)`
	mentionImage  = 1
	mentionThread = 2
)

func Mentioned(
	text string,
) (
	ids []string,
) {
	for _, token := range regexp.MustCompile(mentionPattern).FindAllStringSubmatch(text, -1) {
		id := token[mentionThread]
		skipped := id == "" || token[mentionImage] != ""
		if skipped || slices.Contains(ids, id) {
			continue
		}
		ids = append(ids, id)
	}
	return ids
}
