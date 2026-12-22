package carrier_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"

	lifecyclerecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/carrier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	threadID  = "t1"
	requestID = "11111111-1111-4111-8111-111111111111"
)

type calls struct {
	recorded  []ledger.Entry
	spawned   []delivery.SpawnInput
	failed    []error
	spawnErr  error
	session   string
	connected bool
	displaced int
}

func (c *calls) carrier() carrier.Carrier {
	return carrier.NewCarrier(c.deps())
}

func (c *calls) deps() carrier.Deps {
	return carrier.Deps{
		BeginLaunch: func(string) func() { return func() {} },
		ByRunner: func(runnerID string) (
			model.Runner,
			bool,
		) {
			return model.Runner{ID: runnerID, TerminalSession: c.session}, c.spawnErr == nil
		},
		Connected: func(string) bool { return c.connected },
		Spawn: func(
			_ context.Context,
			_,
			_ string,
			in delivery.SpawnInput,
		) (
			string,
			error,
		) {
			c.spawned = append(c.spawned, in)
			return in.RunnerID, c.spawnErr
		},
		Record: func(
			_ context.Context,
			entry ledger.Entry,
		) (
			string,
			error,
		) {
			c.recorded = append(c.recorded, entry)
			return "moved", nil
		},
		Fail: func(
			_ context.Context,
			_,
			_ string,
			cause error,
		) error {
			c.failed = append(c.failed, cause)
			return cause
		},
		Displace: func(
			_ context.Context,
			_ lease.Hold,
			_ submission.Request[*mapping.AliasDescriptor],
			planned delivery.Plan[*mapping.AliasDescriptor],
		) (
			delivery.Plan[*mapping.AliasDescriptor],
			error,
		) {
			c.displaced++
			return planned, nil
		},
	}
}

func launch(
	t *testing.T,
	c *calls,
) (
	submission.Submission,
	error,
) {
	t.Helper()
	return launchWith(t, c.carrier())
}

func launchWith(
	t *testing.T,
	carrying carrier.Carrier,
) (
	submission.Submission,
	error,
) {
	t.Helper()
	held, _, err := lease.NewHolds(exclusion.NewLocks(), exclusion.NewParks()).Acquire(t.Context(), threadID)
	require.NoError(t, err)
	defer held.Release()
	sending := submission.Request[*mapping.AliasDescriptor]{ID: requestID, Text: "hello", Record: record.Record{ID: threadID}}
	planned := delivery.Plan[*mapping.AliasDescriptor]{
		Provider: "claude", Steps: []spawn.Step{{}}, Conversation: "earlier talk",
	}
	return carrying.Launch(t.Context(), held, sending, planned)
}

func TestCarrierLaunch_RestartsTheProviderWithTheCarrier(t *testing.T) {
	c := &calls{session: "pty-2"}

	got, err := launch(t, c)

	require.NoError(t, err)
	require.Len(t, c.spawned, 1)
	in := c.spawned[0]
	assert.Equal(t, got.RunnerID, in.RunnerID)
	assert.Equal(t, "pty-2", got.TerminalSessionID)
	assert.Equal(t, "hello", in.PromptMessage)
	assert.Equal(t, "earlier talk", in.Conversation)
	assert.Equal(t, "moved", in.MoveNote)
	assert.NotEmpty(t, in.FinalSteps)
	assert.Equal(t, 1, c.displaced)
	require.Len(t, c.recorded, 1)
	assert.Equal(t, prompt.DeliveryRestart, c.recorded[0].Delivery)
	assert.Equal(t, got.RunnerID, c.recorded[0].Carrier)
}

func TestCarrierCommit_AReplacementThatHasNoDeliveryIdentityIsUncertain(t *testing.T) {
	c := &calls{}

	_, err := launch(t, c)

	require.ErrorIs(t, err, submission.ErrOutcomeUnknown)
	require.Len(t, c.failed, 1)
}

func TestCarrierCommit_AReplacementOverAPIIsDelivered(t *testing.T) {
	c := &calls{connected: true}

	got, err := launch(t, c)

	require.NoError(t, err)
	assert.NotEmpty(t, got.RunnerID)
	assert.Empty(t, got.TerminalSessionID)
}

func TestCarrierLaunch_ASpawnFailureIsClassifiedBeforeItSettlesThePrompt(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want error
	}{
		{"the provider refuses the session", supplier.ErrSessionRefused, submission.ErrSessionLost},
		{"the command is missing", port.ErrTerminalCommandNotFound, port.ErrTerminalCommandNotFound},
		{"an unknown failure", assert.AnError, submission.ErrOutcomeUnknown},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := &calls{spawnErr: tc.err}

			_, err := launch(t, c)

			require.ErrorIs(t, err, tc.want)
			require.Len(t, c.failed, 1)
			assert.ErrorIs(t, c.failed[0], tc.want)
		})
	}
}

func TestCarrierLaunch_AProviderThatRefusesTheSessionDuringStartupLosesIt(t *testing.T) {
	c := &calls{}
	live := table.NewTable[runnerexit.Exit]()
	deps := c.deps()
	deps.Spawn = func(
		ctx context.Context,
		thread,
		providerID string,
		in delivery.SpawnInput,
	) (
		string,
		error,
	) {
		spawned := model.Runner{ID: in.RunnerID, ProviderID: providerID, CurrentChatID: thread, TerminalSession: "pty-1"}
		if err := live.Add(spawned); err != nil {
			return "", err
		}
		live.ExitBeforeStart(in.RunnerID)
		return in.RunnerID, newRecorder(live).Record(ctx, spawned, "lost-session", nil)
	}

	_, err := launchWith(t, carrier.NewCarrier(deps))

	assert.Equal(t, submission.ErrSessionLost, err)
	require.Len(t, c.failed, 1)
}

func newRecorder(
	live table.Table[runnerexit.Exit],
) lifecyclerecord.Record {
	quiet := &startup{}
	return lifecyclerecord.NewRecord(lifecyclerecord.Deps{
		Store:   quiet,
		Live:    live,
		Records: quiet,
		Retirer: quiet,
		Divide: func(
			context.Context,
			string,
			string,
			string,
		) {
		},
		Wake:  func() {},
		Touch: quiet,
		Exits: quiet,
	})
}

type startup struct {
	port.Ledger
	supplier.Records
	runner.TurnRetirer
	runner.Exits
}

func (*startup) Append(
	_ context.Context,
	_ string,
	rows ...ledger.Row,
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	return rows, ledger.State{}, nil
}

func (*startup) Apply(
	context.Context,
	asynxModels.Command[record.Record],
) (
	record.Record,
	error,
) {
	return record.Record{}, asynxModels.ErrValidation
}

func (*startup) Touch(
	context.Context,
	string,
) {
}

func (*startup) Reconcile(
	context.Context,
	string,
) string {
	return model.AgentExitResumeFailed
}
