package local

type Kind int

const (
	QueuedPackage Kind = iota
	QueuedUninstall
)
