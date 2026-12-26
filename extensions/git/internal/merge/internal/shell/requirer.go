package shell

type Requirer interface {
	Require(
		op string,
		dir string,
		args ...string,
	) error
}
