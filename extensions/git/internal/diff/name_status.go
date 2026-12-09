package diff

import "strings"

const (
	addedCode      = 'A'
	deletedCode    = 'D'
	pairedEntries  = 3
	plainEntries   = 2
	pathAfterCode  = 1
	newPathOffset  = 2
	tokenSeparator = "\x00"
)

func parseNameStatus(text string) (entries []Summary) {
	tokens := strings.Split(text, tokenSeparator)
	entries = []Summary{}
	for i := 0; i < len(tokens); {
		if tokens[i] == "" {
			i++
			continue
		}
		entry, next := nameStatusEntry(tokens, i)
		entries = append(entries, entry)
		i = next
	}
	return entries
}

func nameStatusEntry(
	tokens []string,
	at int,
) (
	entry Summary,
	next int,
) {
	code := tokens[at]
	if isRenameOrCopy(code) && at+newPathOffset < len(tokens) {
		return Summary{
			OldPath: tokens[at+pathAfterCode],
			Path:    tokens[at+newPathOffset],
			Status:  StatusRenamed,
		}, at + pairedEntries
	}
	entry = Summary{Status: statusOf(code)}
	if at+pathAfterCode < len(tokens) {
		entry.Path = tokens[at+pathAfterCode]
	}
	return entry, at + plainEntries
}

func isRenameOrCopy(code string) bool {
	return strings.HasPrefix(code, string(renamedCode)) || strings.HasPrefix(code, string(copiedCode))
}

func statusOf(code string) FileStatus {
	if code == "" {
		return StatusModified
	}
	switch code[0] {
	case addedCode:
		return StatusAdded
	case deletedCode:
		return StatusDeleted
	case renamedCode, copiedCode:
		return StatusRenamed
	}
	return StatusModified
}
