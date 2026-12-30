package graph

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/dispatch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/probe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/relocate"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/stream"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/substrate"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/watch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/deadline"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/finish"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/native"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/permission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/quietwatch"
	resumesession "github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/unviewed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"
	modeltermwait "github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed"
	snapshotstore "github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/claim"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/quiet"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/seal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/intake"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Built struct {
	Records      *store.Store
	Following    supplier.Records
	Stopper      late.Late[halt.Thread]
	Descriptors  descriptor.Registry
	Lookup       supplier.Descriptors
	Agents       port.HookAgents
	Levels       permission.Levels
	Live         live.Live
	Spawn        probe.SpawnStages
	Discovery    substrate.DiscoveryStages
	Provider     substrate.ProviderStages
	Transcript   substrate.TranscriptStages
	Terminal     live.TerminalStages
	Desk         *answer.Desk
	Claims       claim.Keys
	Seals        seal.Book
	Sending      presence.Running
	Quiet        quiet.Judge
	Watch        quietwatch.Watch
	Deadlines    deadline.Limit
	Sigils       typed.Marks
	Injections   injection.Registry
	Thread       *thread.Thread
	Capabilities live.CapabilityStages
	Feeds        stream.FeedStages
	Watching     late.Late[intake.Watching]
	Ingest       ingest.Ingest
	Termwait     modeltermwait.Watcher
	Runner       runner.Runner
	Stop         runner.StopStages
	Sessions     resumesession.ResumeSessions
	Resuming     late.Late[resumesession.ResumeSessions]
	Lifecycle    lifecycle.Spawn
	Switching    runner.SwitchStages
	Native       native.View
	Compact      relocate.CompactStages
	Moves        relocate.MoveStages
	Handed       finish.Finish
	Unviewed     unviewed.Unviewing
	Prompt       dispatch.PromptStages
	Snapshot     watch.SnapshotStages
	Changes      late.Late[snapshotstore.Changes]
	Send         late.Late[func(
		ctx context.Context,
		threadID string,
		text string,
		requestID string,
	) (
		submission.Submission,
		error,
	)]
	Deliver late.Late[func(
		ctx context.Context,
		threadID string,
		text string,
		requestID string,
		providerID string,
		chosen *selection.Chat,
	) (
		submission.Submission,
		error,
	)]
}
