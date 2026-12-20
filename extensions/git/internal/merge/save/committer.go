package save

type Committer interface {
	Commit(req CommitRequest) error
}

func New(session Session) Committer {
	return saver{session: session}
}
