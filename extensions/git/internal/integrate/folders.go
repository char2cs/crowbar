package integrate

type Folders interface {
	List(space string) (
		folders []Folder,
		err error,
	)
	SetState(
		space string,
		key string,
		state State,
	) error
	Move(
		space string,
		key string,
		parent string,
	) error
}
