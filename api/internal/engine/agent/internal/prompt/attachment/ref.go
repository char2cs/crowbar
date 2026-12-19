package attachment

import "regexp"

const refPattern = `\]\((chats/([^/\s)]+)/attachments/([^/)\s]+))\)`

type ref struct {
	logical  string
	fileName string
}

func findRefs(
	threadID string,
	text string,
) (
	refs []ref,
) {
	for _, match := range regexp.MustCompile(refPattern).FindAllStringSubmatch(text, -1) {
		if match[2] != threadID {
			continue
		}
		refs = append(refs, ref{logical: match[1], fileName: match[3]})
	}
	return refs
}
