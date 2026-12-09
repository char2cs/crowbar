package repoimport

type Repos interface {
	TopLevel(dir string) (
		top string,
		found bool,
		err error,
	)
	Verify(
		repo string,
		rev string,
	) bool
	HeadRef(repo string) (
		ref string,
		found bool,
	)
}
