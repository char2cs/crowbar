package extension_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/extension"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/internal/spy"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestNewRejectsARelativeInstallPath(t *testing.T) {
	t.Parallel()
	life := &spy.FakeLife{}
	installs := extension.New(life, life, life, spy.FakeReads{}).Installs

	_, err := installs.Install(context.Background(), "relative/path")

	require.ErrorIs(t, err, installation.ErrPathNotAbsolute)
	assert.Empty(t, life.Steps)
}

var errBoom = errors.New("boom")

func TestCommandsReachTheFlow(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		run  func(extension.Usecase) error
		want string
	}{
		{name: "uninstall", run: func(m extension.Usecase) error { return m.Installs.Uninstall(context.Background(), "demo") }, want: "uninstall demo"},
		{name: "enable", run: func(m extension.Usecase) error { return m.Power.Enable(context.Background(), "demo") }, want: "enable demo"},
		{name: "disable", run: func(m extension.Usecase) error { return m.Power.Disable(context.Background(), "demo") }, want: "disable demo"},
		{name: "restart", run: func(m extension.Usecase) error { return m.Power.Restart("demo") }, want: "restart demo"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			life := &spy.FakeLife{}
			manager := spy.NewRig(life)

			require.NoError(t, tc.run(manager))

			assert.Equal(t, []string{tc.want}, life.Steps)
		})
	}
}

func TestCommandsRejectABadID(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		run  func(extension.Usecase) error
	}{
		{name: "uninstall", run: func(m extension.Usecase) error { return m.Installs.Uninstall(context.Background(), "Bad Id") }},
		{name: "enable", run: func(m extension.Usecase) error { return m.Power.Enable(context.Background(), "") }},
		{name: "disable", run: func(m extension.Usecase) error { return m.Power.Disable(context.Background(), "9x") }},
		{name: "restart", run: func(m extension.Usecase) error { return m.Power.Restart("a b") }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			life := &spy.FakeLife{}
			manager := spy.NewRig(life)

			err := tc.run(manager)

			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
			assert.Empty(t, life.Steps)
		})
	}
}

func TestCommandsReturnTheFlowRefusal(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		run  func(extension.Usecase) error
	}{
		{name: "uninstall", run: func(m extension.Usecase) error { return m.Installs.Uninstall(context.Background(), "git") }},
		{name: "enable", run: func(m extension.Usecase) error { return m.Power.Enable(context.Background(), "git") }},
		{name: "disable", run: func(m extension.Usecase) error { return m.Power.Disable(context.Background(), "git") }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			manager := spy.NewRig(&spy.FakeLife{Fail: errBoom})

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
		{name: "relative", path: "a.crowbar-ext", want: installation.ErrPathNotAbsolute},
		{name: "empty", path: "", want: installation.ErrPathNotAbsolute},
		{name: "flow failure", path: "/tmp/a.crowbar-ext", fail: errBoom, want: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			manager := spy.NewRig(&spy.FakeLife{Fail: tc.fail, Record: &registry.Record{}})

			_, err := manager.Installs.Install(context.Background(), tc.path)

			require.ErrorIs(t, err, tc.want)
		})
	}
}

func TestInstallReturnsTheView(t *testing.T) {
	t.Parallel()
	life := &spy.FakeLife{Record: &registry.Record{ID: "demo", State: "off", Desired: "disabled"}}
	manager := spy.NewRig(life)

	view, err := manager.Installs.Install(context.Background(), "/tmp/a.crowbar-ext")

	require.NoError(t, err)
	assert.Equal(t, "demo", view.ID)
	assert.Equal(t, []string{"install /tmp/a.crowbar-ext"}, life.Steps)
}

func TestListWrapsTheFailure(t *testing.T) {
	t.Parallel()
	manager := spy.NewRig(&spy.FakeLife{Fail: errBoom})

	views, err := manager.Installs.List(context.Background())

	require.ErrorIs(t, err, errBoom)
	assert.Nil(t, views)
}
