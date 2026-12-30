package port

type Adder interface {
	AddDetached(
		repo string,
		path string,
		commit string,
	) error
}
