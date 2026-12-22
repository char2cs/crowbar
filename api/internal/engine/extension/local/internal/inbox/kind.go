package inbox

type Kind int

const (
	QueuedPackage Kind = iota
	QueuedUninstall
)
