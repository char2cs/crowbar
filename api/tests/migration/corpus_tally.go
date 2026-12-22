package migration

import (
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
)

const marksPerViewedWorkspace = 2

func tallyCorpus(
	world corpusWorld,
) (
	counts CorpusCounts,
) {
	tallySpaces(&counts, world)
	tallyWorkspaces(&counts, world)
	tallyTrees(&counts, world)
	tallyThreads(&counts, world)
	tallyMoves(&counts, world)
	tallyFiles(&counts, world)
	tallyOperations(&counts, world)
	counts.ReviewThreads = len(world.reviews)
	counts.ViewedMarks = len(world.reviews) * marksPerViewedWorkspace
	counts.Folders = counts.Repos + counts.Worktrees + counts.HeldPlaceholders +
		counts.UnheldPlaceholders + counts.HiddenTombstones
	return counts
}

func tallySpaces(
	counts *CorpusCounts,
	world corpusWorld,
) {
	paths := map[string]string{}
	for _, project := range world.projects {
		paths[project.ID] = project.Path
		if project.Deleting {
			counts.DeletingSpaces++
		}
	}
	for _, repo := range world.repos {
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
	counts.Spaces = len(world.projects) + counts.OutsidePathRepos
}

func tallyWorkspaces(
	counts *CorpusCounts,
	world corpusWorld,
) {
	for _, ws := range world.workspaces {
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
	counts *CorpusCounts,
	ws legacy.Workspace,
) {
	counts.Tombstones++
	if ws.Provisioning == legacy.Provisioned {
		counts.HiddenTombstones++
	}
}

func tallyLive(
	counts *CorpusCounts,
	world corpusWorld,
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
	if world.absent[ws.ID] {
		counts.Detached++
	}
}

func tallyPlaceholder(
	counts *CorpusCounts,
	ws legacy.Workspace,
) {
	if ws.HeldByPath != "" {
		counts.HeldPlaceholders++
		return
	}
	counts.UnheldPlaceholders++
}
