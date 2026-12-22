package installation_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

var errBoom = errors.New("boom")

type fakeLife struct {
	Steps    []string
	Record   *registry.Record
	Result   extension.InstallResult
	Declared *registry.Entry
	Fail     error
	FindFail error
}

func (f *fakeLife) Install(
	_ context.Context,
	path string,
) (
	*registry.Record,
	extension.InstallResult,
	error,
) {
	f.Steps = append(f.Steps, "install "+path)
	return f.Record, f.Result, f.Fail
}

func (f *fakeLife) Accept(
	_ context.Context,
	id extension.ID,
	decision registry.Decision,
) error {
	f.Steps = append(f.Steps, "accept "+id.String()+" by "+decision.Client+" at "+decision.At.UTC().Format(time.RFC3339))
	return f.Fail
}

func (f *fakeLife) Find(
	context.Context,
	extension.ID,
) (
	*registry.Record,
	error,
) {
	return f.Record, f.FindFail
}

func (f *fakeLife) Now() time.Time {
	return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
}

func (f *fakeLife) Uninstall(
	_ context.Context,
	id extension.ID,
) error {
	f.Steps = append(f.Steps, "uninstall "+id.String())
	return f.Fail
}

func (f *fakeLife) List(
	context.Context,
) (
	[]*registry.Record,
	error,
) {
	return []*registry.Record{f.Record}, f.Fail
}

func (f *fakeLife) Entry(
	extension.ID,
) (
	registry.Entry,
	bool,
) {
	if f.Declared == nil {
		return registry.Entry{}, false
	}
	return *f.Declared, true
}

func newInstalls(
	life *fakeLife,
) installation.Installs {
	return installation.New(life, life, life)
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
			installs := newInstalls(&fakeLife{Fail: tc.fail, Record: &registry.Record{}})

			_, err := installs.Install(context.Background(), tc.path)

			require.ErrorIs(t, err, tc.want)
		})
	}
}

func TestInstallRefusalsNeverReachTheFlow(t *testing.T) {
	t.Parallel()
	life := &fakeLife{}

	_, err := newInstalls(life).Install(context.Background(), "relative/path")

	require.ErrorIs(t, err, installation.ErrPathNotAbsolute)
	assert.Empty(t, life.Steps)
}

func TestInstallReturnsTheView(t *testing.T) {
	t.Parallel()
	life := &fakeLife{Record: &registry.Record{ID: "demo", State: "off", Desired: "disabled"}}

	view, err := newInstalls(life).Install(context.Background(), "/tmp/a.crowbar-ext")

	require.NoError(t, err)
	assert.Equal(t, "demo", view.ID)
	assert.Equal(t, []string{"install /tmp/a.crowbar-ext"}, life.Steps)
}

func TestInstallAnswersItsOutcome(t *testing.T) {
	t.Parallel()
	for _, result := range []extension.InstallResult{
		extension.Installed,
		extension.AlreadyInstalled,
		extension.Updated,
		extension.AwaitingReview,
	} {
		t.Run(string(result), func(t *testing.T) {
			t.Parallel()
			life := &fakeLife{Record: &registry.Record{ID: "demo"}, Result: result}

			view, err := newInstalls(life).Install(context.Background(), "/tmp/a.crowbar-ext")

			require.NoError(t, err)
			assert.Equal(t, string(result), view.Outcome)
		})
	}
}

func TestAccept(t *testing.T) {
	t.Parallel()
	const accepted = "accept demo by phone at 2026-01-02T03:04:05Z"
	tests := []struct {
		name     string
		id       string
		client   string
		fail     error
		findFail error
		steps    []string
		wantErr  error
		wantCode problem.Code
	}{
		{name: "applies", id: "demo", client: "phone", steps: []string{accepted}},
		{name: "bad id", id: "Bad Id", client: "phone", wantCode: problem.InvalidArgument},
		{name: "unnamed client", id: "demo", wantCode: problem.InvalidArgument},
		{name: "flow refusal", id: "demo", client: "phone", fail: errBoom, steps: []string{accepted}, wantErr: errBoom},
		{name: "unreadable record", id: "demo", client: "phone", findFail: errBoom, steps: []string{accepted}, wantErr: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			life := &fakeLife{Fail: tc.fail, FindFail: tc.findFail, Record: &registry.Record{ID: "demo"}}

			view, err := newInstalls(life).Accept(context.Background(), tc.id, tc.client)

			assert.Equal(t, tc.wantErr != nil, errors.Is(err, errBoom))
			assert.Equal(t, tc.wantCode, codeOf(err))
			assert.Equal(t, tc.steps, life.Steps)
			assert.Equal(t, err == nil, view.ID == "demo")
		})
	}
}

func TestUninstall(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		id       string
		fail     error
		steps    []string
		wantErr  error
		wantCode problem.Code
	}{
		{name: "reaches the flow", id: "demo", steps: []string{"uninstall demo"}},
		{name: "bad id", id: "Bad Id", wantCode: problem.InvalidArgument},
		{name: "flow refusal", id: "git", fail: errBoom, steps: []string{"uninstall git"}, wantErr: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			life := &fakeLife{Fail: tc.fail}

			err := newInstalls(life).Uninstall(context.Background(), tc.id)

			assert.Equal(t, tc.wantErr != nil, errors.Is(err, errBoom))
			assert.Equal(t, tc.wantCode, codeOf(err))
			assert.Equal(t, tc.steps, life.Steps)
		})
	}
}

func codeOf(
	err error,
) problem.Code {
	if err == nil {
		return ""
	}
	code := problem.CodeOf(err)
	if code == problem.Internal {
		return ""
	}
	return code
}

func TestListWrapsTheFailure(t *testing.T) {
	t.Parallel()

	views, err := newInstalls(&fakeLife{Fail: errBoom}).List(context.Background())

	require.ErrorIs(t, err, errBoom)
	assert.Nil(t, views)
}
