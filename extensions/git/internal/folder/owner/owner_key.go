package owner

import "strings"

const (
	repoPrefix      = "repo:"
	worktreeMarker  = "/wt:"
	placeholderMark = "/branch:"
)

func RepoKey(root string) string {
	return repoPrefix + root
}

func WorktreeKey(
	root string,
	path string,
) string {
	return RepoKey(root) + worktreeMarker + path
}

func BranchKey(
	root string,
	branch string,
) string {
	return RepoKey(root) + placeholderMark + branch
}

func ParseKey(key string) (
	owner Owner,
	found bool,
) {
	rest, found := strings.CutPrefix(key, repoPrefix)
	if !found {
		return Owner{}, false
	}
	index, marker := firstMarker(rest)
	if marker == "" {
		return Owner{Kind: KindRepo, Root: rest}, true
	}
	tail := rest[index+len(marker):]
	root := rest[:index]
	if marker == worktreeMarker {
		return Owner{Kind: KindWorktree, Root: root, Path: tail}, true
	}
	return Owner{Kind: KindPlaceholder, Root: root, Branch: tail}, true
}

func ParsePlaced(
	key string,
	path string,
) (
	owner Owner,
	found bool,
) {
	owner, found = ParseKey(key)
	if owner.Kind == KindPlaceholder && path != "" {
		owner.Kind, owner.Path = KindWorktree, path
	}
	return owner, found
}

func firstMarker(rest string) (
	index int,
	marker string,
) {
	index = -1
	for _, candidate := range []string{worktreeMarker, placeholderMark} {
		found := strings.Index(rest, candidate)
		if isEarlier(found, index) {
			index, marker = found, candidate
		}
	}
	return index, marker
}

func isEarlier(
	found int,
	index int,
) bool {
	return found >= 0 && (index < 0 || found < index)
}
