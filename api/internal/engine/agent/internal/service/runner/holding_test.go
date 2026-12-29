package runner_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/hook"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp"
	agentdomain "github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	runnerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/runner"
)

const mcpServer = "crw"

var _ hook.Runners = runner.Runner(nil)

func _(
	runners runner.Runner,
) {
	mcp.New(nil, runners, nil, nil, nil, nil, nil, nil, nil, nil)
}

type tokens struct{}

func (tokens) VerifyRunner(
	token string,
	_ string,
) (
	string,
	error,
) {
	if token == "not-injected" {
		return "", mcpinject.ErrNotFound
	}
	if id, ok := strings.CutPrefix(token, "runner:"); ok {
		return id, nil
	}
	return "", mcpinject.ErrUnauthorized
}

func (t tokens) VerifyRelay(
	token string,
	server string,
) (
	string,
	error,
) {
	return t.VerifyRunner(token, server)
}

func (tokens) VerifyHook(
	token string,
	runnerID string,
) error {
	if token != "runner:"+runnerID {
		return mcpinject.ErrUnauthorized
	}
	return nil
}

type knownRunners struct {
	runnerport.Lookup
}

func (knownRunners) RunnerByID(
	id string,
) (
	model.Runner,
	bool,
) {
	return model.Runner{ID: id, CurrentChatID: "t1"}, id == "r1"
}

func (knownRunners) RecordedRunner(
	context.Context,
	string,
) (
	model.Runner,
	bool,
	error,
) {
	return model.Runner{}, false, nil
}

type noRelays struct {
	ledger.Owners
}

func (noRelays) RelayOwner(
	context.Context,
	string,
) (
	string,
	bool,
	error,
) {
	return "", false, nil
}

type oneRecord struct{}

func (oneRecord) Get(
	_ context.Context,
	id string,
) (
	record.Record,
	error,
) {
	return record.Record{ID: id, SpaceID: "s1", ProviderID: "claude"}, nil
}

type refusingHook struct {
	deadletter.IngestHook
}

func (refusingHook) Hook(
	context.Context,
	string,
	string,
	string,
	[]byte,
	model.Channel,
) (
	deadletter.IngestReply,
	error,
) {
	return deadletter.IngestReply{}, deadletter.ErrUnknownRunner
}

func (refusingHook) Refusals(
	context.Context,
) (
	int,
	error,
) {
	return 2, nil
}

func newRunners() runner.Runner {
	return runner.New(runner.Deps{
		Injector: mcpinject.Injector{Verifier: tokens{}},
		Hook:     refusingHook{},
		Lookup:   knownRunners{},
		Owners:   noRelays{},
		Records:  oneRecord{},
	})
}

func TestRunnersVerify_NamesTheThreadSpaceAndProviderOfALiveRunner(t *testing.T) {
	caller, err := newRunners().Verify(t.Context(), "runner:r1", mcpServer)

	require.NoError(t, err)
	assert.Equal(t, agentdomain.Caller{ThreadID: "t1", SpaceID: "s1", ProviderID: "claude"}, caller)
}

func TestRunnersVerify_RefusesWhatItCannotAttribute(t *testing.T) {
	tests := []struct {
		name  string
		token string
		want  error
	}{
		{"a token nobody minted", "bad", runner.ErrUnauthorized},
		{"a token of a runner that never started", "runner:r-unknown", deadletter.ErrUnknownRunner},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := newRunners().Verify(t.Context(), tc.token, mcpServer)

			assert.ErrorIs(t, err, tc.want)
		})
	}
}

func TestRunnersVerifyHook(t *testing.T) {
	tests := []struct {
		name   string
		token  string
		runner string
		want   error
	}{
		{"the runner's own token needs no injected server", "runner:r1", "r1", nil},
		{"another runner's token", "runner:r2", "r1", runner.ErrUnauthorized},
		{"a malformed token", "bad", "r1", runner.ErrUnauthorized},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := newRunners().VerifyHook(tc.token, tc.runner)

			require.ErrorIs(t, err, tc.want)
		})
	}
}

func TestRunnersRefusalsAreProblems(t *testing.T) {
	tests := []struct {
		name  string
		token string
		want  error
	}{
		{"a token nobody minted", "bad", problem.ErrUnauthorized},
		{"a server the token was not injected for", "not-injected", problem.ErrNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := newRunners().Verify(t.Context(), tc.token, mcpServer)

			assert.ErrorIs(t, err, tc.want)
		})
	}
}

func TestRunnersVerifyRelay_RefusesWhatItCannotAttribute(t *testing.T) {
	tests := []struct {
		name  string
		token string
		want  error
	}{
		{"a token nobody minted", "bad", runner.ErrUnauthorized},
		{"a relay no thread owns", "runner:relay-1", deadletter.ErrUnknownRunner},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := newRunners().VerifyRelay(t.Context(), tc.token, mcpServer)

			assert.ErrorIs(t, err, tc.want)
		})
	}
}

func TestRunnersHook_RefusesARunnerItDoesNotKnow(t *testing.T) {
	_, err := newRunners().Hook(t.Context(), "r-unknown", "claude", "SessionStart", []byte("{}"), model.ChannelHooks)

	assert.ErrorIs(t, err, deadletter.ErrUnknownRunner)
}

func TestRunnersDeadLetterCount_ReadsTheLedgersRefusals(t *testing.T) {
	count, err := newRunners().DeadLetterCount(t.Context())

	require.NoError(t, err)
	assert.Equal(t, 2, count)
}
