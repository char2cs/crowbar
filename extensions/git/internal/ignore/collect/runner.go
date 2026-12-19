package collect

type Runner interface {
	Run(
		dir string,
		args ...string,
	) (
		stdout string,
		err error,
	)
}
