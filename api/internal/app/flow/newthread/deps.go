package newthread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"

	creationport "github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/creation/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/failure"
	launchport "github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/launch/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/placement"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/reprovisioning"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrial/lookup"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrial/step"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrieval"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/roster"
	submissionport "github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/submission/port"
)

type Deps struct {
	Reader interface {
		creationport.CreateThreads
		lookup.RetryThreads
	}
	Editor interface {
		failure.Threads
		launchport.StartThreads
		Create(
			ctx context.Context,
			spec agent.ThreadSpec,
		) (
			agent.Thread,
			error,
		)
		Retry(
			ctx context.Context,
			id string,
		) (
			agent.Thread,
			error,
		)
	}
	Relocator placement.Threads
	Starter   creationport.CreateStarter
	Settler   interface {
		creationport.CreateSettler
		launchport.StartSettler
		failure.Operations
	}
	Operations interface {
		launchport.StartReader
		reprovisioning.Reader
		lookup.RetryReader
	}
	Progress interface {
		launchport.StartProgress
		failure.Progress
		submissionport.SubmitProgress
		step.RetryProgress
	}
	Intents interface {
		submissionport.SubmitIntents
		lookup.RetryIntents
		lookup.RetryAttempts
	}
	Folders interface {
		creationport.CreateFolders
		failure.Folders
		reprovisioning.Folders
		placement.Folders
		roster.Folders
		launchport.StartFolders
		lookup.RetryFolders
	}
	Footing interface {
		creationport.CreateExtensions
		roster.Extensions
	}
	Footers retrieval.Footers
	Submits submissionport.SubmitExtensions
	Retries lookup.RetryExtensions
}
