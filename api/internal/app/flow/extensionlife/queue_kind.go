package extensionlife

type QueueKind int

const (
	QueuedPackage QueueKind = iota
	QueuedUninstall
)
