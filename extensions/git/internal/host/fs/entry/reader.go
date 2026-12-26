package entry

type Reader interface {
	Read(
		path string,
		offset uint64,
		length uint32,
	) (
		data []byte,
		err error,
	)
	ReadFile(path string) (
		content []byte,
		err error,
	)
	ReadDir(path string) (
		entries []Entry,
		err error,
	)
}
