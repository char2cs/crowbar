package projection

import "github.com/char2cs/crowbar/api/internal/domain/extension"

type placing struct {
	FolderID    string       `json:"folderId,omitempty"`
	FolderOwner extension.ID `json:"folderOwner,omitempty"`
}
