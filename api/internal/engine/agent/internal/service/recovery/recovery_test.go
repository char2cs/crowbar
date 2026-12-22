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
	return []record.Record{{ID: "t1"}, {ID: "t2"}}, nil
}

func (b *booting) Restarted(
	_ context.Context,
	threadID string,
) error {
	b.restarted = append(b.restarted, threadID)
	return nil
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
	assert.Equal(t, []string{"threads", "reconcile", "moves", "prompts"}, steps.ran)
}
