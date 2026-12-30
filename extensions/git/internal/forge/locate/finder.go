package locate

type Finder interface {
	All(space string) (
		repositories []Repository,
		err error,
	)
	Named(
		space string,
		name string,
	) (
		repository Repository,
		err error,
	)
}
