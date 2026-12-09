package tool

type ThreadReader interface {
	List(owner string) (
		threads []Thread,
		err error,
	)
}
