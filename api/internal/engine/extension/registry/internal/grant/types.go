package grant

import (
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/activation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/ask"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/capability"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/entry"
)

type (
	Capability = capability.Permission
	Ask        = ask.Request
	Template   = ask.Template
	Tool       = ask.Tool
	Change     = ask.Change
	Verdict    = ask.Verdict
	Grant      = entry.Grant
	State      = entry.State
	Basis      = entry.Basis
	Decision   = entry.Decision
	Unknown    = entry.Unknown
	Turn       = activation.Turn
)

const (
	AgentsStart    = capability.AgentsStart
	MCP            = capability.MCP
	Secret         = capability.Secret
	FSRead         = capability.FSRead
	FSReadWrite    = capability.FSReadWrite
	Approved       = entry.Approved
	NeedsApproval  = entry.NeedsApproval
	Revoked        = entry.Revoked
	BasisInstall   = entry.BasisInstall
	BasisTurnOn    = entry.BasisTurnOn
	BasisApprove   = entry.BasisApprove
	BasisReview    = entry.BasisReview
	Applied        = ask.Applied
	ReviewRequired = ask.ReviewRequired
)

var ErrUnknown = entry.ErrUnknown

func Process(
	name string,
) Capability {
	return capability.Process(name)
}

func Net(
	host string,
) Capability {
	return capability.Net(host)
}

func Use(
	iface string,
) Capability {
	return capability.Use(iface)
}

func ParseID(
	id string,
) (
	extension domainextension.ID,
	granted Capability,
	err error,
) {
	return entry.ParseID(id)
}

func Diff(
	previous Ask,
	next Ask,
) Change {
	return ask.Diff(previous, next)
}
