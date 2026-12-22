package migration

import (
	"cmp"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/tree"
)

const (
	corpusDefaultBranch = "main"
	corpusIconVersion   = 3
	corpusIconBytes     = "\x89PNG\r\n\x1a\ncorpus-icon"
)

func addRepo(
	b *corpusBuilder,
	spec corpusRepoSpec,
) (
	repo legacy.Repository,
	checkout legacy.Workspace,
) {
	repo = legacy.Repository{
		ID:            b.id("repo"),
		ProjectID:     spec.Project.ID,
		Name:          spec.Name,
		Path:          cmp.Or(spec.Path, filepath.Join(spec.Project.Path, spec.Name)),
		PathSlug:      spec.Name,
		DefaultBranch: corpusDefaultBranch,
		AvatarLabel:   spec.Label,
		AvatarColor:   spec.Color,
		AvatarEmoji:   spec.Emoji,
		RemoteURL:     "https://github.com/acme/" + spec.Name + ".git",
		Deleting:      spec.Deleting,
	}
	if spec.HasIcon {
		repo.AvatarHasIcon = true
		repo.AvatarVersion = corpusIconVersion
		b.file(filepath.Join("projects", spec.Project.ID, repo.ID, "icon"), corpusIconBytes)
	}
	b.world.repos = append(b.world.repos, repo)
	b.mkdir(repo.Path)
	b.treeFor(spec.Project.ID).Nodes[repo.ID] = tree.Node{
		ID:       repo.ID,
		Kind:     tree.KindRepo,
		ParentID: spec.NodeParent,
		Order:    b.order(spec.NodeParent),
	}
	checkout = legacy.Workspace{
		ID:           b.id("workspace"),
		RepoID:       repo.ID,
		ProjectID:    spec.Project.ID,
		Branch:       repo.DefaultBranch,
		WorktreePath: repo.Path,
		Provisioning: legacy.Shared,
		IsDefault:    true,
		Kind:         legacy.KindGit,
		CreatedAt:    b.clock(),
		LastActivity: b.clock(),
	}
	b.world.workspaces = append(b.world.workspaces, checkout)
	return repo, checkout
}
