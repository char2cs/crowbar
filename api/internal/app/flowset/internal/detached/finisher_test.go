package detached_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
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
	_ structure.DeleteRequest,
) error {
	return f.walk(ctx)
}

func (f *steppedFlow) Thread(
	ctx context.Context,
	req structure.DeleteRequest,
) (
	deleted []string,
	err error,
) {
	return []string{req.ID}, f.walk(ctx)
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

func untracked() (
	done func(),
) {
	return func() {}
}

func requireGoesOnAtEveryStep(
	t *testing.T,
	remove func(
		ctx context.Context,
		flow *steppedFlow,
		finisher detached.Finisher,
	) error,
) {
	t.Helper()
	for step := range steps {
		ctx, leave := context.WithCancel(t.Context())
		flow := &steppedFlow{leaveAt: step, leave: leave, ended: make(chan []error, 1)}

		_ = remove(ctx, flow, provisioning.NewBackground(untracked))

		assert.Equal(t, []error{nil, nil, nil}, <-flow.ended, "step %d", step)
	}
}
