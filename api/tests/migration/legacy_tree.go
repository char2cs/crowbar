package migration

const legacyUnplaced = "unplaced"

type legacyTree struct {
	ProjectID string                      `json:"projectId"`
	Nodes     map[string]legacyNode       `json:"nodes"`
	Folders   map[string]legacyTreeFolder `json:"folders"`
	Chats     map[string]legacyPlacement  `json:"chats"`
}

func emptyLegacyTree(
	projectID string,
) (
	t legacyTree,
) {
	return legacyTree{
		ProjectID: projectID,
		Nodes:     map[string]legacyNode{},
		Folders:   map[string]legacyTreeFolder{},
		Chats:     map[string]legacyPlacement{},
	}
}
