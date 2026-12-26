package port

type Runner interface {
	Run(req Request) (result Result, err error)
}
