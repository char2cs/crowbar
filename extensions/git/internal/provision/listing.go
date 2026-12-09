package provision

type Listing interface {
	List(space string) (
		specs []Spec,
		err error,
	)
}
