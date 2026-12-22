package watch_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/watch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
)

type noRunners struct{}

func (noRunners) Started() []model.Runner {
	return nil
}

func (noRunners) Screen(
	string,
	uint64,
) (
	string,
	uint64,
	bool,
) {
	return "", 0, false
}

func idleWatcher(
	t *testing.T,
) termwait.Watcher {
	t.Helper()
	return watch.NewTermwait(
		noRunners{}, nil, noRunners{},
		func(
			ctx context.Context,
			providerID string,
		) (
			*descriptor.Descriptor,
			error,
		) {
			return descriptor.New(t.TempDir()).Get(ctx, providerID, nil)
		},
		func(
			string,
			terminal.Wait,
		) {
		},
		exclusion.NewLocks(), nil,
	)
}

func TestTermwaitStage_AThreadNeverWaitingHasNoWait(t *testing.T) {
	assert.Equal(t, terminal.Wait{}, idleWatcher(t).Wait("t1"))
}
