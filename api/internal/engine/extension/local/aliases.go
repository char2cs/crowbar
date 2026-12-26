package local

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/local/internal/inbox"
	"github.com/char2cs/crowbar/api/internal/engine/extension/local/internal/queue"
)

type Entry = inbox.Entry

type Kind = inbox.Kind

type Queued = queue.Package

const (
	QueuedPackage   = inbox.QueuedPackage
	QueuedUninstall = inbox.QueuedUninstall
)
