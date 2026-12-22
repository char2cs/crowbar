package tree

const Unplaced = "unplaced"

type Tree struct {
	ProjectID string               `json:"projectId"`
	Nodes     map[string]Node      `json:"nodes"`
	Folders   map[string]Folder    `json:"folders"`
	Chats     map[string]Placement `json:"chats"`
}

func Empty(
	projectID string,
) (
	t Tree,
) {
	return Tree{
		ProjectID: projectID,
		Nodes:     map[string]Node{},
		Folders:   map[string]Folder{},
		Chats:     map[string]Placement{},
	}
}
