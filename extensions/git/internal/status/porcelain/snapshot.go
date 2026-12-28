package porcelain

type Snapshot struct {
	Branch      string
	Upstream    string
	Ahead       int
	Behind      int
	Added       int
	Deleted     int
	HasCommits  bool
	Uncommitted bool
}
