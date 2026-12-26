package locale

type Spaces interface {
	Get(id string) (
		space Space,
		err error,
	)
	List() []Space
}
