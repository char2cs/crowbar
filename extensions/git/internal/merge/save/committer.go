package save

type Committer interface {
	Commit(req CommitRequest) error
}
