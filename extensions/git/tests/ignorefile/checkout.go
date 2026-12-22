package ignorefile

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
)

const (
	Space    = "space"
	RepoKey  = "git:repo"
	TreeKey  = "git:tree"
	RepoRoot = "/work/repo"
	TreeRoot = "/work/tree"
)

func Repo() listing.Checkout {
	return listing.Checkout{Key: RepoKey, Root: RepoRoot, Kind: listing.KindRepo, BadgeKey: RepoKey}
}

func Tree() listing.Checkout {
	return listing.Checkout{Key: TreeKey, Root: TreeRoot, Kind: listing.KindWorktree, BadgeKey: RepoKey}
}

func ManyLines(count int) string {
	lines := make([]string, 0, count)
	for index := range count {
		lines = append(lines, fmt.Sprintf("pattern-%d", index))
	}
	return strings.Join(lines, "\n")
}
