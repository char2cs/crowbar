package branchout

type Folders interface {
	List(space string) (
		specs []Spec,
		err error,
	)
	Upsert(
		space string,
		spec Spec,
	) error
	Remove(
		space string,
		key string,
	) error
}
