package source

type Working interface {
	Read(
		dir string,
		path string,
	) (text string, present bool, err error)
}
