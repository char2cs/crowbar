package courier_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	git   = extension.ID("git")
	other = extension.ID("other")
)

type fakeSleeper struct {
	slept chan time.Duration
	woken chan time.Time
}

func (s *fakeSleeper) After(
	d time.Duration,
) <-chan time.Time {
	s.slept <- d
	return s.woken
}

type fakeCarrier struct {
	carried chan courier.Errand
	proceed chan struct{}
	pauses  chan time.Duration
}

func (c *fakeCarrier) Pause(
	extension.ID,
) time.Duration {
	select {
	case pause := <-c.pauses:
		return pause
	default:
		return 0
	}
}

func (c *fakeCarrier) Carry(
	ctx context.Context,
	errand courier.Errand,
) {
	c.carried <- errand
	select {
	case <-c.proceed:
	case <-ctx.Done():
	}
}

type rig struct {
	courier courier.Courier
	carrier *fakeCarrier
	sleeper *fakeSleeper
	stop    context.CancelFunc
	done    chan struct{}
}

func newRig(
	t *testing.T,
) (
	r *rig,
) {
	t.Helper()
	carrier := &fakeCarrier{
		carried: make(chan courier.Errand),
		proceed: make(chan struct{}),
		pauses:  make(chan time.Duration, 1),
	}
	sleeper := &fakeSleeper{slept: make(chan time.Duration), woken: make(chan time.Time)}
	r = &rig{courier: courier.New(sleeper, carrier), carrier: carrier, sleeper: sleeper, done: make(chan struct{})}
	ctx, stop := context.WithCancel(t.Context())
	r.stop = stop
	go func() {
		defer close(r.done)
		r.courier.Runner.Run(ctx)
	}()
	t.Cleanup(func() {
		stop()
		<-r.done
	})
	return r
}

func (r *rig) quiet() bool {
	select {
	case <-r.carrier.carried:
		return false
	default:
		return true
	}
}

func folder(
	owner extension.ID,
	key string,
) courier.Errand {
	return courier.Errand{Extension: owner, Event: "fs.changed", SpaceID: "s1", FolderKey: model.FolderKey(key)}
}

func TestErrandsOfAnExtensionAreCarriedOneAtATimeInOrder(t *testing.T) {
	r := newRig(t)

	r.courier.Sender.Send(folder(git, "a"), folder(git, "b"))

	require.Equal(t, folder(git, "a"), <-r.carrier.carried)
	require.True(t, r.quiet())
	r.carrier.proceed <- struct{}{}
	require.Equal(t, folder(git, "b"), <-r.carrier.carried)
}

func TestAnErrandAlreadyWaitingIsNotQueuedTwice(t *testing.T) {
	r := newRig(t)
	r.courier.Sender.Send(folder(git, "a"))
	<-r.carrier.carried

	r.courier.Sender.Send(folder(git, "b"), folder(git, "b"))
	r.courier.Sender.Send(folder(git, "b"), folder(git, "c"))

	r.carrier.proceed <- struct{}{}
	require.Equal(t, folder(git, "b"), <-r.carrier.carried)
	r.carrier.proceed <- struct{}{}
	require.Equal(t, folder(git, "c"), <-r.carrier.carried)
}

func TestAnErrandSentWhileItsOwnIsCarriedRunsAgain(t *testing.T) {
	r := newRig(t)
	r.courier.Sender.Send(folder(git, "a"))
	<-r.carrier.carried

	r.courier.Sender.Send(folder(git, "a"))

	r.carrier.proceed <- struct{}{}
	require.Equal(t, folder(git, "a"), <-r.carrier.carried)
}

func TestABusyExtensionDoesNotHoldBackAnother(t *testing.T) {
	r := newRig(t)
	r.courier.Sender.Send(folder(git, "a"))
	require.Equal(t, folder(git, "a"), <-r.carrier.carried)

	r.courier.Sender.Send(folder(other, "a"))

	require.Equal(t, folder(other, "a"), <-r.carrier.carried)
}

func TestTheNextErrandWaitsOutThePauseOfItsExtension(t *testing.T) {
	r := newRig(t)
	r.carrier.pauses <- 5 * time.Second

	r.courier.Sender.Send(folder(git, "a"))

	require.Equal(t, 5*time.Second, <-r.sleeper.slept)
	require.True(t, r.quiet())
	r.sleeper.woken <- time.Time{}
	require.Equal(t, folder(git, "a"), <-r.carrier.carried)
}

func TestRunEndsWithItsContext(t *testing.T) {
	tests := []struct {
		name string
		busy func(r *rig)
	}{
		{name: "idle", busy: func(*rig) {}},
		{name: "carrying", busy: func(r *rig) {
			r.courier.Sender.Send(folder(git, "a"), folder(git, "b"))
			<-r.carrier.carried
		}},
		{name: "waiting out a pause", busy: func(r *rig) {
			r.carrier.pauses <- time.Hour
			r.courier.Sender.Send(folder(git, "a"))
			<-r.sleeper.slept
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)
			tc.busy(r)

			r.stop()

			<-r.done
			require.True(t, r.quiet())
		})
	}
}
