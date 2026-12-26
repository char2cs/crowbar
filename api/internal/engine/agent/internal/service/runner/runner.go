package runner

import (
	"context"

	agentdomain "github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
)

type Runner interface {
	Verify(
		ctx context.Context,
		token string,
		server string,
	) (
		caller agentdomain.Caller,
		err error,
	)
	VerifyRelay(
		ctx context.Context,
		token string,
		server string,
	) (
		caller agentdomain.Caller,
		err error,
	)
	ToolsEnabled(
		ctx context.Context,
		providerID string,
	) (
		bool,
		error,
	)
	VerifyHook(
		token string,
		runnerID string,
	) error
	Hook(
		ctx context.Context,
		runnerID string,
		provider string,
		event string,
		raw []byte,
		channel model.Channel,
	) (
		deadletter.IngestReply,
		error,
	)
	DeadLetterCount(
		ctx context.Context,
	) (
		int,
		error,
	)
	Holds(
		askID string,
	) bool
	Await(
		ctx context.Context,
		askID string,
	) (
		stdout []byte,
		err error,
	)
}

func New(
	deps Deps,
) Runner {
	return holding{
		injector: deps.Injector,
		hook:     deps.Hook,
		desk:     deps.Desk,
		lookup:   deps.Lookup,
		owners:   deps.Owners,
		records:  deps.Records,
		tools:    deps.Tools,
	}
}
