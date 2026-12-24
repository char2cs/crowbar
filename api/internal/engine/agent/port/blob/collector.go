package blob

type Collector interface {
	Naming() func()
	Collect(
		ref string,
		inUse func(string) (bool, error),
	) error
}
