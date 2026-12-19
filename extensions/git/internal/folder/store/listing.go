package store

type Listing interface {
	List(space string) (
		folders []Stored,
		err error,
	)
}
