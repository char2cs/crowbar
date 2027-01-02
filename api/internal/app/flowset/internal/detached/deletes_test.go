package detached_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flowset/internal/detached"
	"github.com/char2cs/crowbar/api/internal/app/flowset/internal/provisioning"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
)

const steps = 3

var errRefused = errors.New("refused")

type steppedFlow struct {
	leaveAt int
	leave   context.CancelFunc
	refuse  error
	ended   chan []error
}

func (f *steppedFlow) walk(
	ctx context.Context,
) error {
	var seen []error
	for at := range steps {
		if at == f.leaveAt {
			f.leave()
		}
		seen = append(seen, ctx.Err())
	}
	f.ended <- seen
	return f.refuse
}

func (f *steppedFlow) Folder(
	ctx context.Context,
	_ string,
	_ string,
) error {
	return f.walk(ctx)
}

func (f *steppedFlow) Thread(
	ctx context.Context,
	id string,
) (
	deleted []string,
	err error,
) {
	return []string{id}, f.walk(ctx)
}

func (f *steppedFlow) Delete(
	ctx context.Context,
	_ string,
) error {
	return f.walk(ctx)
}

func (f *steppedFlow) Run(
	ctx context.Context,
	_ owned.Task,
) error {
	return f.walk(ctx)
}

func deleteFolder(
	ctx context.Context,
	flow *steppedFlow,
	finisher detached.Finisher,
) error {
	return detached.NewDeletes(flow, finisher).Folder(ctx, "space", "folder")
}

func deleteThread(
	ctx context.Context,
	flow *steppedFlow,
	finisher detached.Finisher,
) error {
	_, err := detached.NewDeletes(flow, finisher).Thread(ctx, "thread")
	return err
}

func deleteSpace(
	ctx context.Context,
	flow *steppedFlow,
	finisher detached.Finisher,
) error {
	return detached.NewSpaces(flow, finisher).Delete(ctx, "space")
}

func untracked() (
	done func(),
) {
	return func() {}
}

func TestRegression_ADeleteGoesOnAtEveryStepItsRequestEndsAt(t *testing.T) {
	tests := map[string]func(
		ctx context.Context,
		flow *steppedFlow,
		finisher detached.Finisher,
	) error{
		"a folder": deleteFolder,
		"a thread": deleteThread,
		"a space":  deleteSpace,
	}
	for name, remove := range tests {
		t.Run(name, func(t *testing.T) {
			for step := range steps {
				ctx, leave := context.WithCancel(t.Context())
				flow := &steppedFlow{leaveAt: step, leave: leave, ended: make(chan []error, 1)}

				_ = remove(ctx, flow, provisioning.NewBackground(untracked))

				assert.Equal(t, []error{nil, nil, nil}, <-flow.ended, "step %d", step)
			}
		})
	}
}

func TestDeletes_TellWhatWasDeletedAndWhatWasRefused(t *testing.T) {
	flow := &steppedFlow{leaveAt: steps, ended: make(chan []error, 2)}
	deletes := detached.NewDeletes(flow, provisioning.NewBackground(untracked))

	deleted, err := deletes.Thread(t.Context(), "thread")

	require.NoError(t, err)
	assert.Equal(t, []string{"thread"}, deleted)

	flow.refuse = errRefused
	deleted, err = deletes.Thread(t.Context(), "thread")

	require.ErrorIs(t, err, errRefused)
	assert.Empty(t, deleted)
}
