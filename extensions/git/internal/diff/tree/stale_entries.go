package tree

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
)

const (
	printableFrom = ' '
	printableTo   = '~'
	quoteByte     = '"'
	backslashByte = '\\'

	renameCandidateRank = 0
	plainRank           = 1
)

func StaleEntries(
	entries []summary.Summary,
	dirty map[string]struct{},
	committed map[string]summary.Count,
) []summary.Summary {
	stale := slices.DeleteFunc(slices.Clone(entries), func(entry summary.Summary) bool {
		return !isStale(entry, dirty, committed)
	})
	slices.SortStableFunc(stale, func(
		left summary.Summary,
		right summary.Summary,
	) int {
		return cmp.Compare(rankOf(left), rankOf(right))
	})
	return stale
}

func rankOf(entry summary.Summary) int {
	if isRenameCandidate(entry) {
		return renameCandidateRank
	}
	return plainRank
}

func isRenameCandidate(entry summary.Summary) bool {
	switch entry.Status {
	case summary.StatusAdded, summary.StatusDeleted, summary.StatusRenamed:
		return true
	case summary.StatusModified, summary.StatusUntracked:
	}
	return false
}

func isStale(
	entry summary.Summary,
	dirty map[string]struct{},
	committed map[string]summary.Count,
) bool {
	oldTouched := entry.OldPath != "" && contains(dirty, entry.OldPath)
	touched := contains(dirty, entry.Path) || oldTouched
	_, counted := committed[entry.Path]
	return touched || !counted || !statusNamesPathExactly(entry.Path)
}

func statusNamesPathExactly(path string) bool {
	return !slices.ContainsFunc([]byte(path), isQuotedByte)
}

func isQuotedByte(char byte) bool {
	outsidePrintable := char <= printableFrom || char > printableTo
	return outsidePrintable || char == quoteByte || char == backslashByte
}

func contains(
	set map[string]struct{},
	path string,
) bool {
	_, found := set[path]
	return found
}

func MergeCounts(
	entries []summary.Summary,
	committed map[string]summary.Count,
	stale []summary.Summary,
	fresh map[string]summary.Count,
) (
	merged map[string]summary.Count,
) {
	merged = make(map[string]summary.Count, len(entries))
	for _, entry := range entries {
		carryCount(merged, committed, entry.Path)
	}
	for _, entry := range stale {
		delete(merged, entry.Path)
		carryCount(merged, fresh, entry.Path)
	}
	return merged
}

func carryCount(
	into map[string]summary.Count,
	from map[string]summary.Count,
	path string,
) {
	if found, ok := from[path]; ok {
		into[path] = found
	}
}
