package recovery_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/recovery"
)

type booting struct {
	ran       []string
	restarted []string
	failing   []string
	listed    int
	failure   error
}

func (b *booting) Recover(
	context.Context,
) error {
	b.ran = append(b.ran, "threads")
	return b.failure
}

func (b *booting) Run(
	context.Context,
) error {
	b.ran = append(b.ran, "reconcile")
	return nil
}

func (b *booting) Resume(
	context.Context,
) error {
	b.ran = append(b.ran, "moves")
	return nil
}

func (b *booting) HoldQueueOnBoot(
	context.Context,
) error {
	b.ran = append(b.ran, "queues")
	return nil
}

func (b *booting) SettleOnBoot(
	context.Context,
) error {
	b.ran = append(b.ran, "prompts")
	return nil
}

func (b *booting) List(
	context.Context,
) (
	[]record.Record,
	error,
) {
	b.listed++
	return []record.Record{{ID: "t1"}, {ID: "t2"}}, nil
}

func (b *booting) Restarted(
	_ context.Context,
	threadID string,
) error {
	b.restarted = append(b.restarted, threadID)
	return nil
}

func (b *booting) Failing(
	context.Context,
) (
	[]string,
	error,
) {
	return b.failing, nil
}

func newRecovery(
	steps *booting,
) recovery.Recover {
	return recovery.New(recovery.Deps{
		Thread: steps, Reconcile: steps, Moves: steps, Prompt: steps, Records: steps, Parked: steps,
	})
}

func TestNew_RunExecutesEveryBootStepEvenWhenOneFails(t *testing.T) {
	failure := errors.New("boot step failed")
	steps := &booting{failure: failure}

	err := newRecovery(steps).Run(t.Context())

	require.ErrorIs(t, err, failure)
	assert.Equal(t, []string{"queues", "threads", "reconcile", "moves", "prompts"}, steps.ran)
}

func TestNew_RunClearsOnlyTheParkedReportsThereAre(t *testing.T) {
	tests := []struct {
		name      string
		failing   []string
		restarted []string
		listed    int
	}{
		{name: "no report reads no thread"},
		{name: "a report of a thread that exists is cleared", failing: []string{"t2"}, restarted: []string{"t2"}, listed: 1},
		{name: "a report of a deleted thread is left alone", failing: []string{"gone"}, listed: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			steps := &booting{failing: tt.failing}

			require.NoError(t, newRecovery(steps).Run(t.Context()))

			assert.Equal(t, tt.restarted, steps.restarted)
			assert.Equal(t, tt.listed, steps.listed)
		})
	}
}
