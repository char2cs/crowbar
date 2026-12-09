package folder

type Listing interface {
	List(space string) (
		folders []Stored,
		err error,
	)
}
