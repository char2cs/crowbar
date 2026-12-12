package extension

type QueueKind int

const (
	QueuedPackage QueueKind = iota
	QueuedUninstall
)
