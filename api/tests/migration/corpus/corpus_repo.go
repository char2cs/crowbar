package corpus

import (
	"cmp"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/tree"
)

const (
	corpusDefaultBranch = "main"
	corpusIconVersion   = 3
	corpusIconBytes     = "\x89PNG\r\n\x1a\ncorpus-icon"
)

func addRepo(
	b *draft.Builder,
	spec corpusRepoSpec,
) (
	repo legacy.Repository,
	checkout legacy.Workspace,
) {
	repo = legacy.Repository{
		ID:            b.ID("repo"),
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
		b.File(filepath.Join("projects", spec.Project.ID, repo.ID, "icon"), corpusIconBytes)
	}
	b.World.Repos = append(b.World.Repos, repo)
	b.Mkdir(repo.Path)
	b.TreeFor(spec.Project.ID).Nodes[repo.ID] = tree.Node{
		ID:       repo.ID,
		Kind:     tree.KindRepo,
		ParentID: spec.NodeParent,
		Order:    b.Order(spec.NodeParent),
	}
	checkout = legacy.Workspace{
		ID:           b.ID("workspace"),
		RepoID:       repo.ID,
		ProjectID:    spec.Project.ID,
		Branch:       repo.DefaultBranch,
		WorktreePath: repo.Path,
		Provisioning: legacy.Shared,
		IsDefault:    true,
		Kind:         legacy.KindGit,
		CreatedAt:    b.Clock(),
		LastActivity: b.Clock(),
	}
	b.World.Workspaces = append(b.World.Workspaces, checkout)
	return repo, checkout
}
