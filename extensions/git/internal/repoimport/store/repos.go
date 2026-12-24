package store

type Repos interface {
	TopLevel(dir string) (
		top string,
		found bool,
		err error,
	)
	Bare(dir string) bool
	Verify(
		repo string,
		rev string,
	) bool
	HeadRef(repo string) (
		ref string,
		found bool,
	)
}
