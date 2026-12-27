package drift

import (
	"cmp"
	"fmt"
	"hash/fnv"
	"maps"
	"slices"
	"strconv"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
)

const (
	localPrefix  = "refs/heads/"
	originPrefix = "refs/remotes/origin/"
	markBase     = 36
	fieldEnd     = "\x00"
)

type comparison struct {
	deps Deps
}

func New(deps Deps) Tracker {
	return comparison{deps: deps}
}

func (c comparison) Moved(
	repository owner.Member,
	tree []owner.Member,
	worktrees []repo.Worktree,
) (
	keys []string,
	err error,
) {
	positions := positionsOf(repository, tree, worktrees)
	tips, err := c.deps.Refs.Tips(repository.Owner.Root, refsOf(positions))
	if err != nil {
		return nil, fmt.Errorf("drift: refs of %s: %w", repository.Spec.Key, err)
	}
	seen, err := c.deps.Seen.Load(repository.Spec.Key)
	if err != nil {
		return nil, fmt.Errorf("drift: load %s: %w", repository.Spec.Key, err)
	}
	marks := map[string]string{}
	for _, at := range positions {
		marks[at.key] = c.markOf(at, tips)
		if seen[at.key] != marks[at.key] {
			keys = append(keys, at.key)
		}
	}
	if maps.Equal(seen, marks) {
		return nil, nil
	}
	if err = c.deps.Seen.Save(repository.Spec.Key, marks); err != nil {
		return nil, fmt.Errorf("drift: save %s: %w", repository.Spec.Key, err)
	}
	return keys, nil
}

func positionsOf(
	repository owner.Member,
	tree []owner.Member,
	worktrees []repo.Worktree,
) (positions []position) {
	members := append([]owner.Member{repository}, tree...)
	for _, m := range tree {
		positions = append(positions, position{
			key:      m.Spec.Key,
			path:     record.PathText(m.Spec.Path),
			standing: standingOf(m, worktrees),
			base:     baseOf(m, members, worktrees),
		})
	}
	return positions
}

func standingOf(
	m owner.Member,
	worktrees []repo.Worktree,
) repo.Worktree {
	path := record.PathText(m.Spec.Path)
	at := slices.IndexFunc(worktrees, func(listed repo.Worktree) bool {
		if path == "" {
			return listed.Branch == m.Owner.Branch
		}
		return listed.Path == path
	})
	if at < 0 {
		return repo.Worktree{Branch: m.Owner.Branch}
	}
	return worktrees[at]
}

func baseOf(
	m owner.Member,
	members []owner.Member,
	worktrees []repo.Worktree,
) string {
	if m.Spec.Parent == nil {
		return ""
	}
	at := slices.IndexFunc(members, func(candidate owner.Member) bool { return candidate.Spec.Key == *m.Spec.Parent })
	if at < 0 {
		return ""
	}
	if members[at].Owner.Kind == owner.KindPlaceholder {
		return members[at].Owner.Branch
	}
	parent := standingOf(members[at], worktrees)
	return cmp.Or(parent.Branch, parent.Head)
}

func refsOf(positions []position) (refs []string) {
	for _, at := range positions {
		if at.standing.Branch != "" {
			refs = append(refs, originPrefix+at.standing.Branch)
		}
		if at.base != "" {
			refs = append(refs, localPrefix+at.base, originPrefix+at.base)
		}
	}
	slices.Sort(refs)
	return slices.Compact(refs)
}

func (c comparison) markOf(
	at position,
	tips map[string]string,
) string {
	fields := []string{
		at.standing.Path,
		at.standing.Branch,
		at.standing.Head,
		strconv.FormatBool(at.standing.Prunable),
		strconv.FormatBool(at.standing.Locked),
		at.base,
		tips[localPrefix+at.base],
		tips[originPrefix+at.base],
		tips[originPrefix+at.standing.Branch],
		strconv.FormatUint(c.writtenAt(at.path), markBase),
	}
	digest := fnv.New64a()
	for _, field := range fields {
		_, _ = digest.Write([]byte(field + fieldEnd))
	}
	return strconv.FormatUint(digest.Sum64(), markBase)
}

func (c comparison) writtenAt(path string) uint64 {
	if path == "" {
		return 0
	}
	return c.deps.Indexes.Written(path)
}
