package corpus

import (
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/plan"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
)

const marksPerViewedWorkspace = 2

func tallyCorpus(
	world draft.World,
) (
	counts plan.Counts,
) {
	tallySpaces(&counts, world)
	tallyWorkspaces(&counts, world)
	tallyTrees(&counts, world)
	tallyThreads(&counts, world)
	tallyMoves(&counts, world)
	tallyFiles(&counts, world)
	tallyOperations(&counts, world)
	counts.ReviewThreads = len(world.Reviews)
	counts.ViewedMarks = len(world.Reviews) * marksPerViewedWorkspace
	counts.Folders = counts.Repos + counts.Worktrees + counts.HeldPlaceholders +
		counts.UnheldPlaceholders + counts.HiddenTombstones
	return counts
}

func tallySpaces(
	counts *plan.Counts,
	world draft.World,
) {
	paths := map[string]string{}
	for _, project := range world.Projects {
		paths[project.ID] = project.Path
		if project.Deleting {
			counts.DeletingSpaces++
		}
	}
	for _, repo := range world.Repos {
		counts.Repos++
		inside := strings.HasPrefix(repo.Path, paths[repo.ProjectID]+string(filepath.Separator))
		if !inside {
			counts.OutsidePathRepos++
		}
		if repo.Deleting {
			counts.DeletingRepos++
		}
		if repo.AvatarHasIcon {
			counts.IconedRepos++
		}
	}
	counts.Spaces = len(world.Projects) + counts.OutsidePathRepos
}

func tallyWorkspaces(
	counts *plan.Counts,
	world draft.World,
) {
	for _, ws := range world.Workspaces {
		switch {
		case ws.Kind == legacy.KindHome:
		case ws.IsDefault:
			counts.DefaultCheckouts++
		case ws.Status == legacy.StatusDeleted:
			tallyTombstone(counts, ws)
		default:
			tallyLive(counts, world, ws)
		}
	}
}

func tallyTombstone(
	counts *plan.Counts,
	ws legacy.Workspace,
) {
	counts.Tombstones++
	if ws.Provisioning == legacy.Provisioned {
		counts.HiddenTombstones++
	}
}

func tallyLive(
	counts *plan.Counts,
	world draft.World,
	ws legacy.Workspace,
) {
	locked := ws.Status == legacy.StatusLocked
	nonDefaultStrategy := ws.MergeStrategy == legacy.MergeStrategySquash || ws.MergeStrategy == legacy.MergeStrategyRebase
	handedOff := locked || nonDefaultStrategy
	if handedOff || ws.LockOverride != nil {
		counts.HandOffs++
	}
	if ws.Provisioning == legacy.Placeholder {
		tallyPlaceholder(counts, ws)
		return
	}
	counts.Worktrees++
	if locked && ws.LockOverride == nil {
		counts.ImportLocked++
	}
	if world.Absent[ws.ID] {
		counts.Detached++
	}
}

func tallyPlaceholder(
	counts *plan.Counts,
	ws legacy.Workspace,
) {
	if ws.HeldByPath != "" {
		counts.HeldPlaceholders++
		return
	}
	counts.UnheldPlaceholders++
}
