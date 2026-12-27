package save

type Committer interface {
	Stage(
		dir string,
		paths []string,
	) error
	Commit(req CommitRequest) error
}
