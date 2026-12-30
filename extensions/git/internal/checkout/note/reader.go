package note

type Reader interface {
	Find(
		space string,
		path string,
	) (
		held Note,
		found bool,
		err error,
	)
	List(space string) (
		held []Note,
		err error,
	)
}
