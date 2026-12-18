package registry

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/directory"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/exit"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/standing"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

type (
	Action         = contribution.Action
	Confirm        = contribution.Confirm
	DirectoryInput = contribution.DirectoryInput
	Entry          = contribution.Entry
	Event          = contribution.Event
	Folders        = contribution.Folders
	Function       = contribution.Function
	IconSource     = contribution.IconSource
	Interface      = contribution.Interface
	NewThreadOpen  = contribution.NewThreadOpen
	Offer          = contribution.Offer
	Opens          = contribution.Opens
	Package        = contribution.Package
	Reader         = contribution.Reader
	Set            = contribution.Set
	Setting        = contribution.Setting
	Snapshot       = contribution.Snapshot
	Tool           = contribution.Tool
	Ask            = grant.Ask
	Book           = grant.Book
	Capability     = grant.Capability
	Decision       = grant.Decision
	Grant          = grant.Grant
	Grants         = grant.Approvals
	Template       = grant.Template
	Verdict        = grant.Verdict
	Candidate      = record.Candidate
	Outcome        = record.Outcome
	Record         = record.Entry
	Release        = record.Release
	ToolDefinition = tool.Definition
	ToolSelection  = tool.Selection
	FolderOwner    = directory.FolderOwner
	Provision      = directory.Provision
)

const (
	AgentsStartCapability   = grant.AgentsStart
	SecretCapability        = grant.Secret
	FSReadCapability        = grant.FSRead
	FSReadWriteCapability   = grant.FSReadWrite
	VerdictApplied          = grant.Applied
	VerdictReviewRequired   = grant.ReviewRequired
	OutcomeInstall          = record.OutcomeInstall
	OutcomeAlreadyInstalled = record.OutcomeAlreadyInstalled
	OutcomeUpdate           = record.OutcomeUpdate
	ReservedID              = record.ReservedID
)

var (
	ErrBundled = record.ErrBundled
	ErrStillOn = record.ErrStillOn
)

func ProcessCapability(
	name string,
) Capability {
	return grant.Process(name)
}

func NetCapability(
	host string,
) Capability {
	return grant.Net(host)
}

func UseCapability(
	iface string,
) Capability {
	return grant.Use(iface)
}

func NewReader(
	packages Package,
) *Reader {
	return contribution.NewReader(packages)
}

func Decode(
	data []byte,
) (
	bundle.UnpackSpec,
	error,
) {
	return contribution.Decode(data)
}

func ExitOf(
	message string,
) int {
	return exit.Of(message)
}

type (
	BootOwners    = standing.BootOwners
	CallDirectory = standing.CallDirectory
	RecordList    = standing.RecordList
	ToolServers   = standing.ToolServers
)

func NewBootOwners(
	registry *Registry,
) *BootOwners {
	return standing.NewBootOwners(registry.standing)
}

func NewCallDirectory(
	registry *Registry,
) *CallDirectory {
	return standing.NewCallDirectory(registry.standing)
}

func NewRecordList(
	registry *Registry,
) *RecordList {
	return standing.NewRecordList(registry)
}

func NewToolServers(
	registry *Registry,
) *ToolServers {
	return standing.NewToolServers(registry, registry.declarations, registry.grants, registry.tools)
}
