package diff

import (
	"strconv"
	"strings"
)

const (
	numstatFields = 3
	numstatSplit  = "\t"
	binaryCount   = "-"
	binaryCounted = -1
	unreadable    = 0
)

func parseNumstat(text string) (counts map[string]count) {
	tokens := strings.Split(text, tokenSeparator)
	counts = make(map[string]count, len(tokens))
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
	found count,
	next int,
) {
	fields := strings.SplitN(tokens[at], numstatSplit, numstatFields)
	if len(fields) < numstatFields {
		return "", count{}, at + pathAfterCode
	}
	found = count{additions: parseCount(fields[0]), deletions: parseCount(fields[1])}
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
