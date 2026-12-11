package file

type Creator interface {
	CreateFile(
		root string,
		path string,
	) error
	CreateDir(
		root string,
		path string,
	) error
}
