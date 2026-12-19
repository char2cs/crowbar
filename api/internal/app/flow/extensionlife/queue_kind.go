package extensionlife

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

type QueueKind = extension.QueueKind

const (
	QueuedPackage   = extension.QueuedPackage
	QueuedUninstall = extension.QueuedUninstall
)
