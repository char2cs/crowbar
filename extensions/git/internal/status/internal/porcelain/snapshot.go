package porcelain

type Snapshot struct {
	Branch     string
	Upstream   string
	Ahead      int
	Behind     int
	Entries    []Entry
	Conflicts  []string
	Added      int
	Deleted    int
	HasCommits bool
}
