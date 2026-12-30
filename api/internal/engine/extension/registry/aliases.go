package registry

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/directory"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

type (
	Action         = contribution.Action
	Confirm        = contribution.Confirm
	DirectoryInput = contribution.DirectoryInput
	Entry          = contribution.Entry
	Event          = contribution.Event
	Folders        = contribution.Folders
	Flow           = contribution.Flow
	FlowBadge      = contribution.FlowBadge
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
	Change         = grant.Change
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
	Turn           = grant.Turn
	FolderOwner    = directory.FolderOwner
	Provision      = directory.Provision
)

const (
	AgentsStartCapability      = grant.AgentsStart
	AgentsBackgroundCapability = grant.AgentsBackground
	ThreadsReadCapability      = grant.ThreadsRead
	WebReturnCapability        = grant.WebReturn
	InstructionsCapability     = grant.Instructions
	ProcessAnyCapability       = grant.ProcessAny
	NetAnyCapability           = grant.NetAny
	UseAnyCapability           = grant.UseAny
	SecretCapability           = grant.Secret
	FSReadCapability           = grant.FSRead
	FSReadWriteCapability      = grant.FSReadWrite
	VerdictApplied             = grant.Applied
	VerdictReviewRequired      = grant.ReviewRequired
	OutcomeInstall             = record.OutcomeInstall
	OutcomeAlreadyInstalled    = record.OutcomeAlreadyInstalled
	OutcomeUpdate              = record.OutcomeUpdate
	ReservedID                 = record.ReservedID
)

var (
	ErrBundled = record.ErrBundled
	ErrStillOn = record.ErrStillOn
)
