package file

type Mover interface {
	Copy(
		root string,
		source string,
		dest string,
	) error
	Rename(
		root string,
		oldPath string,
		newPath string,
	) error
	Delete(
		root string,
		path string,
	) error
}
