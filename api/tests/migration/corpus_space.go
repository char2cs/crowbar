package migration

import (
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/tree"
)

func addProject(
	b *corpusBuilder,
	seed legacy.Project,
) (
	project legacy.Project,
	home legacy.Workspace,
) {
	project = seed
	project.ID = b.id("project")
	project.Path = filepath.Join(b.home, "work", project.Name)
	project.LastActivity = b.clock()
	project.Order = b.order("projects")
	b.world.projects = append(b.world.projects, project)
	b.mkdir(project.Path)
	home = legacy.Workspace{
		ID:           b.id("workspace"),
		ProjectID:    project.ID,
		WorktreePath: project.Path,
		Kind:         legacy.KindHome,
		Provisioning: legacy.Shared,
		IsDefault:    true,
		CreatedAt:    b.clock(),
		LastActivity: b.clock(),
	}
	b.world.workspaces = append(b.world.workspaces, home)
	return project, home
}

func addSpaceFolder(
	b *corpusBuilder,
	project legacy.Project,
	home legacy.Workspace,
	name string,
	parent string,
) string {
	return putFolder(b, project.ID, tree.TreeFolder{Name: name, HomeID: home.ID}, parent)
}

func addRepoFolder(
	b *corpusBuilder,
	project legacy.Project,
	repo legacy.Repository,
	name string,
	parent string,
) string {
	return putFolder(b, project.ID, tree.TreeFolder{Name: name, RepositoryID: repo.ID}, parent)
}

func putFolder(
	b *corpusBuilder,
	treeKey string,
	folder tree.TreeFolder,
	parent string,
) string {
	folder.ID = b.id("folder")
	t := b.treeFor(treeKey)
	t.Folders[folder.ID] = folder
	t.Nodes[folder.ID] = tree.Node{
		ID:       folder.ID,
		Kind:     tree.KindFolder,
		ParentID: parent,
		Order:    b.order(parent),
		Name:     folder.Name,
	}
	return folder.ID
}
