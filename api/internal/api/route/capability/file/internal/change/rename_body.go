package change

type renameBody struct {
	Path    string `json:"path"`
	NewPath string `json:"newPath"`
}
