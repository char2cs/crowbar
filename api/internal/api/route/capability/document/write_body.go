package document

type writeBody struct {
	ThreadID string `json:"workspaceId"`
	Path     string `json:"path"`
	Content  string `json:"content"`
	Encoding string `json:"encoding"`
}
