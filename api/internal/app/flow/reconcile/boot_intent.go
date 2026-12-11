package reconcile

type bootIntent struct {
	Folder       string `json:"folder"`
	ParentThread string `json:"parentThreadId"`
	Prompt       string `json:"prompt"`
	Provider     string `json:"provider"`
	Surface      string `json:"surface"`
}
