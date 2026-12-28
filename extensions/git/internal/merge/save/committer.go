package save

type Committer interface {
	Stage(
		dir string,
		chosen []string,
		leaving []string,
	) error
	Commit(req CommitRequest) error
}
