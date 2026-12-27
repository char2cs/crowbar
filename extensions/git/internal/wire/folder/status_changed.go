package folder

type statusChanged struct {
	FolderKey string   `json:"folderKey"`
	FolderID  string   `json:"folderId"`
	ThreadIDs []string `json:"threadIds,omitempty"`
}
