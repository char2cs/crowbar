package extension_test

import (
	"context"
	"errors"
	"testing"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	engine "github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

var errBoom = errors.New("boom")

type fakeLife struct {
	steps  []string
	record *registry.Record
	entry  *registry.Entry
	fail   error
}

func (f *fakeLife) Install(
	_ context.Context,
	path string,
) (
	*registry.Record,
	error,
) {
	f.steps = append(f.steps, "install "+path)
	return f.record, f.fail
}

func (f *fakeLife) Uninstall(
	_ context.Context,
	id domainextension.ID,
) error {
	f.steps = append(f.steps, "uninstall "+id.String())
	return f.fail
}

func (f *fakeLife) Enable(
	_ context.Context,
	id domainextension.ID,
) error {
	f.steps = append(f.steps, "enable "+id.String())
	return f.fail
}

func (f *fakeLife) Disable(
	_ context.Context,
	id domainextension.ID,
) error {
	f.steps = append(f.steps, "disable "+id.String())
	return f.fail
}

func (f *fakeLife) Restart(
	id domainextension.ID,
) {
	f.steps = append(f.steps, "restart "+id.String())
}

func (f *fakeLife) List(
	context.Context,
) (
	[]*registry.Record,
	error,
) {
	return []*registry.Record{f.record}, f.fail
}

func (f *fakeLife) Entry(
	domainextension.ID,
) (
	registry.Entry,
	bool,
) {
	if f.entry == nil {
		return registry.Entry{}, false
	}
	return *f.entry, true
}

type fakeReads struct {
	safe engine.SafeMode
}

func (fakeReads) Contributions() registry.Snapshot {
	return registry.Snapshot{Revision: 7, Entries: []registry.Entry{{ID: "bare", UIDigest: "d"}, richEntry()}}
}

func (fakeReads) Catalogue() registry.Catalogue {
	return registry.Catalogue{Revision: 9}
}

func (f fakeReads) SafeMode() engine.SafeMode {
	return f.safe
}

type rig struct {
	installs extension.Installs
	power    extension.Power
	reads    extension.Reader
}

func newRig(
	life *fakeLife,
) rig {
	installs, power, reads := extension.New(life, life, life, fakeReads{})
	return rig{installs: installs, power: power, reads: reads}
}

func TestCommandsReachTheFlow(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		run  func(rig) error
		want string
	}{
		{name: "uninstall", run: func(m rig) error { return m.installs.Uninstall(context.Background(), "demo") }, want: "uninstall demo"},
		{name: "enable", run: func(m rig) error { return m.power.Enable(context.Background(), "demo") }, want: "enable demo"},
		{name: "disable", run: func(m rig) error { return m.power.Disable(context.Background(), "demo") }, want: "disable demo"},
		{name: "restart", run: func(m rig) error { return m.power.Restart("demo") }, want: "restart demo"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			life := &fakeLife{}
			manager := newRig(life)

			require.NoError(t, tc.run(manager))

			assert.Equal(t, []string{tc.want}, life.steps)
		})
	}
}

func TestCommandsRejectABadID(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		run  func(rig) error
	}{
		{name: "uninstall", run: func(m rig) error { return m.installs.Uninstall(context.Background(), "Bad Id") }},
		{name: "enable", run: func(m rig) error { return m.power.Enable(context.Background(), "") }},
		{name: "disable", run: func(m rig) error { return m.power.Disable(context.Background(), "9x") }},
		{name: "restart", run: func(m rig) error { return m.power.Restart("a b") }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			life := &fakeLife{}
			manager := newRig(life)

			err := tc.run(manager)

			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
			assert.Empty(t, life.steps)
		})
	}
}

func TestCommandsReturnTheFlowRefusal(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		run  func(rig) error
	}{
		{name: "uninstall", run: func(m rig) error { return m.installs.Uninstall(context.Background(), "git") }},
		{name: "enable", run: func(m rig) error { return m.power.Enable(context.Background(), "git") }},
		{name: "disable", run: func(m rig) error { return m.power.Disable(context.Background(), "git") }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			manager := newRig(&fakeLife{fail: errBoom})

			require.ErrorIs(t, tc.run(manager), errBoom)
		})
	}
}

func TestInstallRequiresAnAbsolutePath(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		path string
		fail error
		want error
	}{
		{name: "relative", path: "a.crowbar-ext", want: extension.ErrPathNotAbsolute},
		{name: "empty", path: "", want: extension.ErrPathNotAbsolute},
		{name: "flow failure", path: "/tmp/a.crowbar-ext", fail: errBoom, want: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			manager := newRig(&fakeLife{fail: tc.fail, record: &registry.Record{}})

			_, err := manager.installs.Install(context.Background(), tc.path)

			require.ErrorIs(t, err, tc.want)
		})
	}
}

func TestInstallReturnsTheView(t *testing.T) {
	t.Parallel()
	life := &fakeLife{record: &registry.Record{ID: "demo", State: "off", Desired: "disabled"}}
	manager := newRig(life)

	view, err := manager.installs.Install(context.Background(), "/tmp/a.crowbar-ext")

	require.NoError(t, err)
	assert.Equal(t, "demo", view.ID)
	assert.Equal(t, []string{"install /tmp/a.crowbar-ext"}, life.steps)
}

func TestListWrapsTheFailure(t *testing.T) {
	t.Parallel()
	manager := newRig(&fakeLife{fail: errBoom})

	views, err := manager.installs.List(context.Background())

	require.ErrorIs(t, err, errBoom)
	assert.Nil(t, views)
}
