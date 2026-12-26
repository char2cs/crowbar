package operation

type bootIntent struct {
	Folder          string `json:"folder"`
	ParentThread    string `json:"parentThreadId"`
	Prompt          string `json:"prompt"`
	Provider        string `json:"provider"`
	Model           string `json:"model"`
	Effort          string `json:"effort"`
	PermissionLevel string `json:"permissionLevel"`
	Surface         string `json:"surface"`
}
