package prompt_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

const runInterval = time.Millisecond

func TestTermwaitRunSweepsAtOnceAndThenOnTheClock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newTermWorld(t)
		w.showTrust()
		wait := prompt.NewTermwait(w.deps(runInterval))
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		wait.Run(ctx)
		<-w.signal
		require.Len(t, w.publications(), 1)
		assert.True(t, w.publications()[0].wait.Waiting)

		w.showIdle()
		<-w.signal

		published := w.publications()
		require.Len(t, published, 2)
		assert.Equal(t, domain.AgentTerminalWait{}, published[1].wait)
		cancel()
	})
}

func TestTermwaitRunParksWhileNoRunnerIsLiveAndWakesOnDemand(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newTermWorld(t)
		w.noRunner()
		wait := prompt.NewTermwait(w.deps(runInterval))
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		wait.Run(ctx)
		synctest.Wait()
		assert.Equal(t, 1, w.runners.callCount())

		w.runners.set(w.runner(termSession))
		wait.Wake()
		synctest.Wait()

		assert.Greater(t, w.runners.callCount(), 1)
		cancel()
	})
}

func TestTermwaitRunStopsWithItsContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := newTermWorld(t)
		wait := prompt.NewTermwait(w.deps(runInterval))
		ctx, cancel := context.WithCancel(t.Context())

		wait.Run(ctx)
		synctest.Wait()
		cancel()
		synctest.Wait()
		calls := w.runners.callCount()
		wait.Wake()
		synctest.Wait()

		assert.Equal(t, calls, w.runners.callCount())
	})
}
