package status

type Git interface {
	Run(
		dir string,
		args ...string,
	) (Output, error)
}
