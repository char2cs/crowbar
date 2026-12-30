package power_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/power"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const extensionID = extension.ID("flow")

var errBoom = errors.New("boom")

type journal struct {
	steps []string
}

func (j *journal) add(
	step string,
) {
	j.steps = append(j.steps, step)
}

type fakePower struct {
	journal *journal
	fail    error
}

func (f *fakePower) Enable(
	_ context.Context,
	id extension.ID,
	decision registry.Decision,
) error {
	f.journal.add("enable " + id.String() + " by " + decision.Client)
	return f.fail
}

func (f *fakePower) Disable(
	_ context.Context,
	id extension.ID,
) error {
	f.journal.add("disable " + id.String())
	return f.fail
}

func (f *fakePower) Restart(
	id extension.ID,
) {
	f.journal.add("restart " + id.String())
}

type fakeCancel struct {
	journal *journal
	fail    error
}

func (f *fakeCancel) Cancel(
	_ context.Context,
	id extension.ID,
) error {
	f.journal.add("cancel " + id.String())
	return f.fail
}

type fakeChats struct {
	journal *journal
	fail    error
}

func (f *fakeChats) HaltOwned(
	_ context.Context,
	id extension.ID,
) error {
	f.journal.add("halt the chats of " + id.String())
	return f.fail
}

type rig struct {
	journal *journal
	chats   *fakeChats
	cancel  *fakeCancel
	power   *fakePower
}

func newRig() *rig {
	steps := &journal{}
	return &rig{
		journal: steps,
		chats:   &fakeChats{journal: steps},
		cancel:  &fakeCancel{journal: steps},
		power:   &fakePower{journal: steps},
	}
}

func (r *rig) switcher() power.Switcher {
	return power.New(r.cancel, r.power, r.chats)
}

func TestSwitching(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		run  func(switcher power.Switcher) error
		want []string
	}{
		{"enable", func(s power.Switcher) error {
			return s.Enable(context.Background(), extensionID, registry.Decision{Client: "phone"})
		}, []string{"cancel flow", "enable flow by phone"}},
		{"disable", func(s power.Switcher) error { return s.Disable(context.Background(), extensionID) }, []string{"disable flow", "halt the chats of flow"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			setup := newRig()
			require.NoError(t, tt.run(setup.switcher()))
			assert.Equal(t, tt.want, setup.journal.steps)

			failing := newRig()
			failing.power.fail = errBoom
			require.ErrorIs(t, tt.run(failing.switcher()), errBoom)
		})
	}
}

func TestRestartReachesTheExtension(t *testing.T) {
	t.Parallel()
	setup := newRig()

	setup.switcher().Restart(extensionID)

	assert.Equal(t, []string{"restart flow"}, setup.journal.steps)
}

func TestSwitchingOffReportsAChatItCouldNotEnd(t *testing.T) {
	t.Parallel()
	setup := newRig()
	setup.chats.fail = errBoom

	require.ErrorIs(t, setup.switcher().Disable(context.Background(), extensionID), errBoom)
}
