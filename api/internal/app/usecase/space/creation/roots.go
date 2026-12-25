package creation

type Roots interface {
	Resolve(
		path string,
	) (
		resolved string,
		err error,
	)
}
