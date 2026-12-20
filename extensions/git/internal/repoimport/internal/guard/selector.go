package guard

type Selector interface {
	Branches(top string) []string
	Exists(
		top string,
		branch string,
	) (
		exists bool,
		err error,
	)
}
