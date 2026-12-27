package errand

type Spreader interface {
	Spread(
		name string,
		space string,
		folders []string,
	) error
}
