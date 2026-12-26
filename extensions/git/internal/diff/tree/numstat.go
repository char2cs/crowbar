package tree

import (
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
)

const (
	numstatFields = 3
	numstatSplit  = "\t"
	binaryCount   = "-"
	binaryCounted = -1
	unreadable    = 0
)

func ParseNumstat(text string) (counts map[string]summary.Count) {
	tokens := cli.Records(text, tokenSeparator)
	counts = make(map[string]summary.Count, len(tokens))
	for i := 0; i < len(tokens); {
		if tokens[i] == "" {
			i++
			continue
		}
		path, found, next := numstatEntry(tokens, i)
		if path != "" {
			counts[path] = found
		}
		i = next
	}
	return counts
}

func numstatEntry(
	tokens []string,
	at int,
) (
	path string,
	found summary.Count,
	next int,
) {
	fields := strings.SplitN(tokens[at], numstatSplit, numstatFields)
	if len(fields) < numstatFields {
		return "", summary.Count{}, at + pathAfterCode
	}
	found = summary.Count{Additions: parseCount(fields[0]), Deletions: parseCount(fields[1])}
	if fields[2] != "" {
		return fields[2], found, at + pathAfterCode
	}
	if at+newPathOffset < len(tokens) {
		return tokens[at+newPathOffset], found, at + pairedEntries
	}
	return "", found, at + pathAfterCode
}

func parseCount(text string) int {
	if text == binaryCount {
		return binaryCounted
	}
	number, err := strconv.Atoi(text)
	if err != nil {
		return unreadable
	}
	return number
}
