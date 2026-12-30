package courier_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	git   = extension.ID("git")
	other = extension.ID("other")
)

type fakeCarrier struct {
	carried chan courier.Errand
	proceed chan struct{}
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
	}
	r = &rig{courier: courier.New(carrier), carrier: carrier, done: make(chan struct{})}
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

func TestTwoErrandsOfOneNameForOneSpaceBothArrive(t *testing.T) {
	r := newRig(t)
	first := courier.Errand{Extension: git, Event: "job.ended", SpaceID: "s1", Payload: `{"key":"a"}`, Receipt: "a"}
	second := courier.Errand{Extension: git, Event: "job.ended", SpaceID: "s1", Payload: `{"key":"b"}`, Receipt: "b"}

	r.courier.Sender.Send(first, second)

	require.Equal(t, first, <-r.carrier.carried)
	r.carrier.proceed <- struct{}{}
	require.Equal(t, second, <-r.carrier.carried)
}
