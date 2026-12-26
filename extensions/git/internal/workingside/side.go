package workingside

type Side interface {
	Read(
		dir string,
		path string,
	) (
		text string,
		present bool,
		err error,
	)
}
