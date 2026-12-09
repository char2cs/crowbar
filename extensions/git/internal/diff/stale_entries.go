package diff

import (
	"cmp"
	"slices"
)

const (
	printableFrom = ' '
	printableTo   = '~'
	quoteByte     = '"'
	backslashByte = '\\'

	renameCandidateRank = 0
	plainRank           = 1
)

func staleEntries(
	entries []Summary,
	dirty map[string]struct{},
	committed map[string]count,
) []Summary {
	stale := slices.DeleteFunc(slices.Clone(entries), func(entry Summary) bool {
		return !isStale(entry, dirty, committed)
	})
	slices.SortStableFunc(stale, func(
		left Summary,
		right Summary,
	) int {
		return cmp.Compare(rankOf(left), rankOf(right))
	})
	return stale
}

func rankOf(entry Summary) int {
	if isRenameCandidate(entry) {
		return renameCandidateRank
	}
	return plainRank
}

func isRenameCandidate(entry Summary) bool {
	switch entry.Status {
	case StatusAdded, StatusDeleted, StatusRenamed:
		return true
	}
	return false
}

func isStale(
	entry Summary,
	dirty map[string]struct{},
	committed map[string]count,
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

func mergeCounts(
	entries []Summary,
	committed map[string]count,
	stale []Summary,
	fresh map[string]count,
) (
	merged map[string]count,
) {
	merged = make(map[string]count, len(entries))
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
	into map[string]count,
	from map[string]count,
	path string,
) {
	if found, ok := from[path]; ok {
		into[path] = found
	}
}
