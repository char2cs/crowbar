package store

type Listing interface {
	List(space string) (
		folders []Entry,
		err error,
	)
}
