package settle

type Leaver interface {
	Stoppable(
		dir string,
		op string,
		args ...string,
	) error
}
