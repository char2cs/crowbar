package extensionlife

import "github.com/char2cs/crowbar/api/internal/engine/extension/local"

type QueueKind = local.Kind

const (
	QueuedPackage   = local.QueuedPackage
	QueuedUninstall = local.QueuedUninstall
)
