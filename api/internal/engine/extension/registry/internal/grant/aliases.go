package grant

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/ask"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/entry"
)

type (
	Capability = ask.Permission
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
	Turn       = entry.Turn
)

const (
	AgentsStart    = ask.AgentsStart
	MCP            = ask.MCP
	Secret         = ask.Secret
	FSRead         = ask.FSRead
	FSReadWrite    = ask.FSReadWrite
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
