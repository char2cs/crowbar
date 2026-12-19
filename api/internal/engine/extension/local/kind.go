package local

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/local/internal/role"
)

type Kind = role.Kind

const (
	QueuedPackage   = role.QueuedPackage
	QueuedUninstall = role.QueuedUninstall
)
