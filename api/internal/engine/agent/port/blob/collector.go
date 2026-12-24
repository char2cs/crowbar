package blob

type Collector interface {
	Store
	Naming() func()
	Collect(
		ref string,
		inUse func(string) (bool, error),
	) error
}
