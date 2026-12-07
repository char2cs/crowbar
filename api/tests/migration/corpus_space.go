package migration

import (
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

func (b *corpusBuilder) addProject(
	seed domain.Project,
) (
	project domain.Project,
	home domain.Workspace,
) {
	project = seed
	project.ID = b.id("project")
	project.Path = filepath.Join(b.home, "work", project.Name)
	project.LastActivity = b.clock()
	project.Order = b.order("projects")
	b.world.projects = append(b.world.projects, project)
	b.mkdir(project.Path)
	home = domain.Workspace{
		ID:           b.id("workspace"),
		ProjectID:    project.ID,
		WorktreePath: project.Path,
		Kind:         domain.WorkspaceKindHome,
		Provisioning: domain.WorkspaceShared,
		IsDefault:    true,
		CreatedAt:    b.clock(),
		LastActivity: b.clock(),
	}
	b.world.workspaces = append(b.world.workspaces, home)
	return project, home
}

func (b *corpusBuilder) addSpaceFolder(
	project domain.Project,
	home domain.Workspace,
	name string,
	parent string,
) string {
	return b.putFolder(project.ID, tree.Folder{Name: name, HomeID: home.ID}, parent)
}

func (b *corpusBuilder) addRepoFolder(
	project domain.Project,
	repo domain.Repository,
	name string,
	parent string,
) string {
	return b.putFolder(project.ID, tree.Folder{Name: name, RepoID: repo.ID}, parent)
}

func (b *corpusBuilder) putFolder(
	treeKey string,
	folder tree.Folder,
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
