package installation_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/extensionview/activityview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainhealth "github.com/char2cs/crowbar/api/internal/domain/extension/health"
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/tool"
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

	Records   []*registry.Record
	Lines     []notice.StatusLine
	Reported  notice.Facts
	Left      []tool.Limits
	LeftFail  error
	Sick      domainhealth.Health
	Pending   *notice.Review[registry.Entry]
	ReadFail  error
	Keychain  bool
	KeyFail   error
	KeyAsked  int
	Granted   []registry.Grant
	GrantFail error
	Digest    string
	Seen      string
}

func (f *fakeLife) Review(
	context.Context,
	extension.ID,
) (
	string,
	error,
) {
	return f.Digest, f.ReadFail
}

func (f *fakeLife) Waiting(
	context.Context,
	extension.ID,
) (
	notice.Review[registry.Entry],
	bool,
	error,
) {
	if f.Pending == nil {
		return notice.Review[registry.Entry]{}, false, f.ReadFail
	}
	return *f.Pending, true, f.ReadFail
}

func (f *fakeLife) StatusLines(
	extension.ID,
) []notice.StatusLine {
	return f.Lines
}

func (f *fakeLife) Facts(
	extension.ID,
) notice.Facts {
	return f.Reported
}

func (f *fakeLife) LeftOutBy(
	context.Context,
	extension.ID,
) (
	[]tool.Limits,
	error,
) {
	return f.Left, f.LeftFail
}

func (f *fakeLife) Health(
	extension.ID,
) domainhealth.Health {
	return f.Sick
}

func (f *fakeLife) KeychainAvailable(
	context.Context,
) (
	bool,
	error,
) {
	f.KeyAsked++
	return f.Keychain, f.KeyFail
}

func (f *fakeLife) Grants(
	context.Context,
	extension.ID,
) (
	[]registry.Grant,
	error,
) {
	return f.Granted, f.GrantFail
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
	f.Seen = decision.Reviewed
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
	if f.Records != nil {
		return f.Records, f.Fail
	}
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
	return installation.New(life, life, life, life)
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

			view, err := newInstalls(life).Accept(context.Background(), tc.id, tc.client, "")

			assert.Equal(t, tc.wantErr != nil, errors.Is(err, errBoom))
			assert.Equal(t, tc.wantCode, codeOf(err))
			assert.Equal(t, tc.steps, life.Steps)
			assert.Equal(t, err == nil, view.ID == "demo")
		})
	}
}

func TestUninstall(t *testing.T) {
	t.Parallel()
	kept := notice.SecretsRemain{Extension: "demo", Entry: "entry.demo"}
	tests := []struct {
		name     string
		id       string
		fail     error
		steps    []string
		wantErr  error
		wantCode problem.Code
		told     string
	}{
		{name: "secrets left behind are told", id: "demo", fail: kept, steps: []string{"uninstall demo"}, told: kept.Error()},
		{name: "reaches the flow", id: "demo", steps: []string{"uninstall demo"}},
		{name: "bad id", id: "Bad Id", wantCode: problem.InvalidArgument},
		{name: "flow refusal", id: "git", fail: errBoom, steps: []string{"uninstall git"}, wantErr: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			life := &fakeLife{Fail: tc.fail}

			told, err := newInstalls(life).Uninstall(context.Background(), tc.id)

			assert.Equal(t, tc.told, told)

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

func TestListReadsWhatEachExtensionIsDoing(t *testing.T) {
	t.Parallel()
	record := &registry.Record{ID: "demo", Desired: "enabled", State: "idle", Staged: &registry.Release{Version: "2.0.0"}}
	life := &fakeLife{
		Record:   record,
		Lines:    []notice.StatusLine{{Tone: "info", Text: "ready"}},
		Reported: notice.Facts{Title: "Programs", Rows: []notice.Fact{{Label: "Git", Value: "2"}}},
		Left:     []tool.Limits{{DisplayName: "Hermes", Servers: 16}},
		Sick:     domainhealth.Health{State: domainhealth.StateCrashed, Reason: "gave up"},
		Pending:  &notice.Review[registry.Entry]{Version: "2.0.0", Grants: []string{"mcp"}},
		Granted:  []registry.Grant{{Capability: registry.SecretCapability}},
	}

	views, err := newInstalls(life).List(context.Background())

	require.NoError(t, err)
	assert.Len(t, views[0].Status, 1)
	require.NotNil(t, views[0].Facts)
	assert.Equal(t, "Programs", views[0].Facts.Title)
	assert.Equal(t, []activityview.AgentLimit{{Agent: "Hermes", Extensions: 15}}, views[0].LeftOutBy)
	assert.Equal(t, "crashed", views[0].State)
	assert.True(t, views[0].NeedsKeychain)
	require.NotNil(t, views[0].Staged)
	assert.Equal(t, []string{"mcp"}, views[0].Staged.Grants)
	assert.Equal(t, "2.0.0", views[0].StagedVersion)
	assert.Equal(t, "idle", string(record.State))
}

func TestListShowsNoStagedWithoutAWaitingUpdate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		record *registry.Record
	}{
		{name: "nothing staged", record: &registry.Record{ID: "demo"}},
		{name: "nothing waiting", record: &registry.Record{ID: "demo", Staged: &registry.Release{Version: "2.0.0"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			views, err := newInstalls(&fakeLife{Record: tc.record}).List(context.Background())

			require.NoError(t, err)
			assert.Nil(t, views[0].Staged)
		})
	}
}

func TestListAsksForTheKeychainOnce(t *testing.T) {
	t.Parallel()
	life := &fakeLife{Records: []*registry.Record{{ID: "a"}, {ID: "b"}}}

	views, err := newInstalls(life).List(context.Background())

	require.NoError(t, err)
	assert.Len(t, views, 2)
	assert.Equal(t, 1, life.KeyAsked)
}

func TestEveryAnswerCarriesTheDeclaredSettingsOfAnExtensionThatIsOff(t *testing.T) {
	t.Parallel()
	declared := &registry.Entry{}
	declared.Contributions.Settings = []registry.Setting{{Key: "demo.on", Type: "boolean", Default: true}}
	declared.Contributions.SettingsPage = "ui/index.html#settings"
	record := &registry.Record{ID: "demo", Desired: "disabled", State: "off"}
	tests := []struct {
		name     string
		declared *registry.Entry
		want     string
	}{
		{name: "declared", declared: declared, want: `{"settings":[{"key":"demo.on","section":"","title":"","description":"",
			"type":"boolean","default":true,"scope":""}],"settingsPage":"ui/index.html#settings"}`},
		{name: "declares none", declared: &registry.Entry{}, want: `{"settings":[],"settingsPage":""}`},
		{name: "manifest cannot be read", want: `{}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			installs := newInstalls(&fakeLife{Record: record, Declared: tc.declared})

			listed, err := installs.List(context.Background())
			require.NoError(t, err)
			installed, err := installs.Install(context.Background(), "/tmp/a.crowbar-ext")
			require.NoError(t, err)
			accepted, err := installs.Accept(context.Background(), "demo", "phone", "")
			require.NoError(t, err)

			assertSettings(t, tc.want, listed[0], installed, accepted)
		})
	}
}

func assertSettings(
	t *testing.T,
	want string,
	views ...any,
) {
	t.Helper()
	for _, view := range views {
		assert.JSONEq(t, want, settingsOf(t, view))
	}
}

func settingsOf(
	t *testing.T,
	view any,
) string {
	t.Helper()
	encoded, err := json.Marshal(view)
	require.NoError(t, err)
	fields := map[string]json.RawMessage{}
	require.NoError(t, json.Unmarshal(encoded, &fields))
	kept := map[string]json.RawMessage{}
	for _, name := range []string{"settings", "settingsPage"} {
		if value, found := fields[name]; found {
			kept[name] = value
		}
	}
	shown, err := json.Marshal(kept)
	require.NoError(t, err)
	return string(shown)
}

func TestListFailsWhenAReadFails(t *testing.T) {
	t.Parallel()
	staged := &registry.Record{ID: "demo", Staged: &registry.Release{Version: "2.0.0"}}
	tests := []struct {
		name string
		life *fakeLife
	}{
		{name: "keychain", life: &fakeLife{Record: staged, KeyFail: errBoom}},
		{name: "tool limits", life: &fakeLife{Record: staged, LeftFail: errBoom}},
		{name: "grants", life: &fakeLife{Record: staged, GrantFail: errBoom}},
		{name: "waiting", life: &fakeLife{Record: staged, ReadFail: errBoom}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := newInstalls(tc.life).List(context.Background())

			require.ErrorIs(t, err, errBoom)
		})
	}
}

func TestAcceptCarriesWhatThePersonSaw(t *testing.T) {
	t.Parallel()
	life := &fakeLife{Record: &registry.Record{ID: "demo"}}

	_, err := newInstalls(life).Accept(context.Background(), "demo", "desktop", "abc")

	require.NoError(t, err)
	assert.Equal(t, "abc", life.Seen)
}

func TestListCarriesTheDigestOfWhatTurningOnWouldApprove(t *testing.T) {
	t.Parallel()
	life := &fakeLife{Records: []*registry.Record{{ID: "demo"}}, Digest: "abc"}

	views, err := newInstalls(life).List(context.Background())

	require.NoError(t, err)
	require.Len(t, views, 1)
	assert.Equal(t, "abc", views[0].Review)
}
