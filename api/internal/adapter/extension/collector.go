package extension

type collector interface {
	Collect(
		ref string,
		inUse func(string) (bool, error),
	) error
}
