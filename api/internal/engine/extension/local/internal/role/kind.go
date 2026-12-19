package role

type Kind int

const (
	QueuedPackage Kind = iota
	QueuedUninstall
)
