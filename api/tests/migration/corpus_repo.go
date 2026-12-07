package migration

import (
	"cmp"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

const (
	corpusDefaultBranch = "main"
	corpusIconVersion   = 3
	corpusIconBytes     = "\x89PNG\r\n\x1a\ncorpus-icon"
)

func (b *corpusBuilder) addRepo(
	spec corpusRepoSpec,
) (
	repo domain.Repository,
	checkout domain.Workspace,
) {
	repo = domain.Repository{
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
	checkout = domain.Workspace{
		ID:           b.id("workspace"),
		RepoID:       repo.ID,
		ProjectID:    spec.Project.ID,
		Branch:       repo.DefaultBranch,
		WorktreePath: repo.Path,
		Provisioning: domain.WorkspaceShared,
		IsDefault:    true,
		Kind:         domain.WorkspaceKindGit,
		CreatedAt:    b.clock(),
		LastActivity: b.clock(),
	}
	b.world.workspaces = append(b.world.workspaces, checkout)
	return repo, checkout
}
