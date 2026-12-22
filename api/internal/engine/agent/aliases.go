package agent

import (
	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/slash"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/snapshot"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/retractor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/importer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/creator"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	ChannelAPI      = model.ChannelAPI
	ChannelHooks    = model.ChannelHooks
	SurfaceChat     = model.SurfaceChat
	SurfaceTerminal = model.SurfaceTerminal
)

type (
	Caller           = agent.Caller
	Channel          = model.Channel
	ChatSelection    = selection.Chat
	Frame            = frame.Frame
	HookReply        = deadletter.IngestReply
	ImportedOwner    = importer.ImportedOwner
	ImportedThread   = importer.ImportedThread
	Ports            = port.Set
	PromptSubmission = submission.Submission
	RetractResult    = retractor.Result
	RowsPage         = frame.RowsPage
	SlashCatalog     = slash.Catalog
	StoredAttachment = attachment.StoredAttachment
	Telemetry        = telemetry.Telemetry
	Thread           = record.Record
	ThreadSnapshot   = snapshot.Thread
	ThreadSpec       = creator.Spec
)
