package tree

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
)

const (
	addedCode      = 'A'
	deletedCode    = 'D'
	pairedEntries  = 3
	plainEntries   = 2
	pathAfterCode  = 1
	newPathOffset  = 2
	tokenSeparator = "\x00"
)

func ParseNameStatus(text string) (entries []summary.Summary) {
	tokens := cli.Records(text, tokenSeparator)
	entries = []summary.Summary{}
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
	entry summary.Summary,
	next int,
) {
	code := tokens[at]
	if isRenameOrCopy(code) && at+newPathOffset < len(tokens) {
		return summary.Summary{
			OldPath: tokens[at+pathAfterCode],
			Path:    tokens[at+newPathOffset],
			Status:  summary.StatusRenamed,
		}, at + pairedEntries
	}
	entry = summary.Summary{Status: statusOf(code)}
	if at+pathAfterCode < len(tokens) {
		entry.Path = tokens[at+pathAfterCode]
	}
	return entry, at + plainEntries
}

func isRenameOrCopy(code string) bool {
	return strings.HasPrefix(code, string(renamedCode)) || strings.HasPrefix(code, string(copiedCode))
}

func statusOf(code string) summary.FileStatus {
	if code == "" {
		return summary.StatusModified
	}
	switch code[0] {
	case addedCode:
		return summary.StatusAdded
	case deletedCode:
		return summary.StatusDeleted
	case renamedCode, copiedCode:
		return summary.StatusRenamed
	}
	return summary.StatusModified
}
