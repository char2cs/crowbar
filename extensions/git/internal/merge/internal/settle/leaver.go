package settle

type Leaver interface {
	Stoppable(
		dir string,
		op string,
		args ...string,
	) error
}

func New(session Session) Leaver {
	return settler{session: session}
}
