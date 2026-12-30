package document

type writeBody struct {
	ThreadID    string `json:"workspaceId"`
	SpaceID     string `json:"space"`
	FolderID    string `json:"folder"`
	Path        string `json:"path"`
	Content     string `json:"content"`
	Encoding    string `json:"encoding"`
	BaseVersion string `json:"baseVersion"`
}
