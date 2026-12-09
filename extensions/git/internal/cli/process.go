package cli

type Process interface {
	Run(cmd Command) (child Child, err error)
}
