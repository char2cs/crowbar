package orphan

type Store interface {
	Add(pid int) (err error)
	Remove(group int) (err error)
}

func NewStore(
	dir string,
) (
	store Store,
	err error,
) {
	opened, err := openRecords(dir)
	if err != nil {
		return nil, err
	}
	return opened, nil
}
