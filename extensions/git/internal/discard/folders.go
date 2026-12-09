package discard

type Folders interface {
	List(space string) (
		folders []Folder,
		err error,
	)
	Reparent(
		space string,
		key string,
		parent string,
	) error
	Remove(
		space string,
		key string,
	) error
}
