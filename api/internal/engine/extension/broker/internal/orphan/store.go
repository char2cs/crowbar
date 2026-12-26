package orphan

type Store interface {
	Add(pid int) (err error)
	Remove(group int) (err error)
}
