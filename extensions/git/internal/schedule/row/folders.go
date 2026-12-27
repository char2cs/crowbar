package row

type Folders interface {
	Outline(space string) (
		folders []Folder,
		err error,
	)
	Near(
		space string,
		key string,
	) (
		folders []Folder,
		err error,
	)
	Reparent(
		space string,
		key string,
		parent string,
	) error
}
