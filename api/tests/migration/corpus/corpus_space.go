package corpus

import (
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/tree"
)

func addProject(
	b *draft.Builder,
	seed legacy.Project,
) (
	project legacy.Project,
	home legacy.Workspace,
) {
	project = seed
	project.ID = b.ID("project")
	project.Path = filepath.Join(b.Home, "work", project.Name)
	project.LastActivity = b.Clock()
	project.Order = b.Order("projects")
	b.World.Projects = append(b.World.Projects, project)
	b.Mkdir(project.Path)
	home = legacy.Workspace{
		ID:           b.ID("workspace"),
		ProjectID:    project.ID,
		WorktreePath: project.Path,
		Kind:         legacy.KindHome,
		Provisioning: legacy.Shared,
		IsDefault:    true,
		CreatedAt:    b.Clock(),
		LastActivity: b.Clock(),
	}
	b.World.Workspaces = append(b.World.Workspaces, home)
	return project, home
}

func addSpaceFolder(
	b *draft.Builder,
	project legacy.Project,
	home legacy.Workspace,
	name string,
	parent string,
) string {
	return putFolder(b, project.ID, tree.TreeFolder{Name: name, HomeID: home.ID}, parent)
}

func addRepoFolder(
	b *draft.Builder,
	project legacy.Project,
	repo legacy.Repository,
	name string,
	parent string,
) string {
	return putFolder(b, project.ID, tree.TreeFolder{Name: name, RepositoryID: repo.ID}, parent)
}

func putFolder(
	b *draft.Builder,
	treeKey string,
	folder tree.TreeFolder,
	parent string,
) string {
	folder.ID = b.ID("folder")
	t := b.TreeFor(treeKey)
	t.Folders[folder.ID] = folder
	t.Nodes[folder.ID] = tree.Node{
		ID:       folder.ID,
		Kind:     tree.KindFolder,
		ParentID: parent,
		Order:    b.Order(parent),
		Name:     folder.Name,
	}
	return folder.ID
}
