package migration

import (
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	gitdomain "github.com/char2cs/crowbar/api/internal/domain/git"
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
		case ws.Kind == domain.WorkspaceKindHome:
		case ws.IsDefault:
			counts.DefaultCheckouts++
		case ws.Status == domain.WorkspaceStatusDeleted:
			tallyTombstone(counts, ws)
		default:
			tallyLive(counts, world, ws)
		}
	}
}

func tallyTombstone(
	counts *CorpusCounts,
	ws domain.Workspace,
) {
	counts.Tombstones++
	if ws.Provisioning == domain.WorkspaceProvisioned {
		counts.HiddenTombstones++
	}
}

func tallyLive(
	counts *CorpusCounts,
	world corpusWorld,
	ws domain.Workspace,
) {
	locked := ws.Status == domain.WorkspaceStatusLocked
	nonDefaultStrategy := ws.MergeStrategy == gitdomain.MergeStrategySquash || ws.MergeStrategy == gitdomain.MergeStrategyRebase
	handedOff := locked || nonDefaultStrategy
	if handedOff || ws.LockOverride != nil {
		counts.HandOffs++
	}
	if ws.Provisioning == domain.WorkspacePlaceholder {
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
	ws domain.Workspace,
) {
	if ws.HeldByPath != "" {
		counts.HeldPlaceholders++
		return
	}
	counts.UnheldPlaceholders++
}
