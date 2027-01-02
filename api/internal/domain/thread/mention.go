package thread

import (
	"regexp"
	"slices"
)

const (
	mentionPattern = "(?s)```.*?(?:```|\\z)|`[^`]*`|\\\\.|" +
		`(!?)\[((?:\\.|[^\\\]\n])+)\]\(chats/([A-Za-z0-9_-]+)\)`
	mentionImage  = 1
	mentionName   = 2
	mentionThread = 3
	escapedMark   = `\\([[:punct:]])`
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

func Spoken(
	text string,
) string {
	mentions := regexp.MustCompile(mentionPattern)
	escapes := regexp.MustCompile(escapedMark)
	return mentions.ReplaceAllStringFunc(text, func(
		found string,
	) string {
		token := mentions.FindStringSubmatch(found)
		if token[mentionThread] == "" || token[mentionImage] != "" {
			return found
		}
		return escapes.ReplaceAllString(token[mentionName], "$1")
	})
}
