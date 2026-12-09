package branchimport

type retryState struct {
	Branch string `json:"branch"`
	Sha    string `json:"sha"`
}
