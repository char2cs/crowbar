package model

type State struct {
	Installed bool
	Enabled   bool
	Version   string
	Digest    string
	Seq       int
	Spaces    []string
	Folders   []FolderRow
	Threads   []ThreadRow
	Pending   []PendingRow
	Emitted   []string
	Keys      map[string]string
	Roots     map[string]string
	Taken     []string
	Retried   []string
	Refusals  int
	Deletions []string
}
