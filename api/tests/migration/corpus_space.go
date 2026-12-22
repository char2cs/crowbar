package migration

import (
	"path/filepath"
)

func addProject(
	b *corpusBuilder,
	seed legacyProject,
) (
	project legacyProject,
	home legacyWorkspace,
) {
	project = seed
	project.ID = b.id("project")
	project.Path = filepath.Join(b.home, "work", project.Name)
	project.LastActivity = b.clock()
	project.Order = b.order("projects")
	b.world.projects = append(b.world.projects, project)
	b.mkdir(project.Path)
	home = legacyWorkspace{
		ID:           b.id("workspace"),
		ProjectID:    project.ID,
		WorktreePath: project.Path,
		Kind:         legacyKindHome,
		Provisioning: legacyShared,
		IsDefault:    true,
		CreatedAt:    b.clock(),
		LastActivity: b.clock(),
	}
	b.world.workspaces = append(b.world.workspaces, home)
	return project, home
}

func addSpaceFolder(
	b *corpusBuilder,
	project legacyProject,
	home legacyWorkspace,
	name string,
	parent string,
) string {
	return putFolder(b, project.ID, legacyTreeFolder{Name: name, HomeID: home.ID}, parent)
}

func addRepoFolder(
	b *corpusBuilder,
	project legacyProject,
	repo legacyRepository,
	name string,
	parent string,
) string {
	return putFolder(b, project.ID, legacyTreeFolder{Name: name, RepositoryID: repo.ID}, parent)
}

func putFolder(
	b *corpusBuilder,
	treeKey string,
	folder legacyTreeFolder,
	parent string,
) string {
	folder.ID = b.id("folder")
	t := b.treeFor(treeKey)
	t.Folders[folder.ID] = folder
	t.Nodes[folder.ID] = legacyNode{
		ID:       folder.ID,
		Kind:     legacyNodeKindFolder,
		ParentID: parent,
		Order:    b.order(parent),
		Name:     folder.Name,
	}
	return folder.ID
}
