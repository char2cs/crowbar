package source

type Files interface {
	Read(
		path string,
		offset uint64,
		length uint32,
	) ([]byte, error)
}
