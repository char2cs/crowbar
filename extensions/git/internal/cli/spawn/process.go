package spawn

type Process interface {
	Run(cmd Command) (child Child, err error)
}
