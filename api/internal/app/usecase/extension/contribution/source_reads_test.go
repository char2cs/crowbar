package contribution_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/contributionview"
	"github.com/char2cs/crowbar/api/internal/app/model/contributionview/newthread"
	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/contribution"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

type fakeSource struct {
	safe shape.SafeMode
}

func (fakeSource) Contributions() registry.Snapshot {
	return registry.Snapshot{Revision: 7, Entries: []registry.Entry{{ID: "bare", UIDigest: "d"}, richEntry()}}
}

func (fakeSource) Catalogue() registry.Catalogue {
	return registry.Catalogue{Revision: 9}
}

func (f fakeSource) SafeMode() shape.SafeMode {
	return f.safe
}

func one[T any](
	_ []T,
) []T {
	return make([]T, 1)
}

func richEntry() (
	entry registry.Entry,
) {
	entry = registry.Entry{ID: "rich", Name: "Rich", UIDigest: "d"}
	set := &entry.Contributions
	set.IDETabs = one(set.IDETabs)
	set.IDETabs[0].ID, set.IDETabs[0].Title, set.IDETabs[0].Entry = "t", "T", "e"
	set.Views = one(set.Views)
	set.Views[0].ID, set.Views[0].Entry, set.Views[0].For = "v", "e", "f"
	set.Modals = one(set.Modals)
	set.Modals[0].Params = []string{"p"}
	set.Commands = one(set.Commands)
	set.Commands[0].Opens = &registry.Opens{Modal: "m"}
	set.Actions = one(set.Actions)
	set.Actions[0].Opens = &registry.Opens{NewThread: &registry.NewThreadOpen{Mode: "fresh"}}
	set.Actions[0].Input = &registry.DirectoryInput{Title: "Dir", Submit: "Go"}
	set.Actions[0].Confirm = &registry.Confirm{Destructive: true}
	set.Flows = one(set.Flows)
	set.Flows[0].ID, set.Flows[0].Question, set.Flows[0].Submit = "new", "What?", "a.go"
	set.Flows[0].Instructions = "flows/secret.md"
	set.Flows[0].Badge = &registry.FlowBadge{Icon: "star", Label: "New"}
	set.Shortcuts = one(set.Shortcuts)
	set.Shortcuts[0].Show = []string{"tabs.openFile"}
	set.Settings = []registry.Setting{{
		Key: "rich.on", Section: "S", Title: "On", Description: "d", Type: "boolean", Default: true, Scope: "global",
	}}
	set.Sidebars = one(set.Sidebars)
	set.Sidebars[0].ID, set.Sidebars[0].Title, set.Sidebars[0].Icon, set.Sidebars[0].Entry = "changes", "Changes", "i", "e"
	set.SettingsPage = "ui/index.html#settings"
	set.Folders.Owner, set.Folders.Rename, set.Folders.Icon, set.Folders.Remove = true, "git.rename", "git.change-icon", "git.remove"
	set.Folders.IconSources = []registry.IconSource{{ID: "forge", Label: "GitHub", Icon: "star"}}
	return entry
}

func TestReaderServesTheRootSnapshots(t *testing.T) {
	t.Parallel()
	reads := contribution.New(fakeSource{}, fakeSource{})

	assert.Equal(t, uint64(7), reads.Contributions().Cursor)
	assert.Equal(t, uint64(9), reads.Catalogue().Revision)
}

func TestContributionsViewIsCamelCaseWithEmptySlices(t *testing.T) {
	t.Parallel()
	view := contribution.New(fakeSource{}, fakeSource{}).Contributions()

	body, err := json.Marshal(view.Extensions[0])

	require.NoError(t, err)
	for _, want := range []string{
		`"id":"bare"`, `"uiDigest":"d"`, `"ideTabs":[]`, `"views":[]`,
		`"modals":[]`, `"commands":[]`, `"flows":[]`, `"shortcuts":[]`, `"actions":[]`, `"slots":[]`, `"settings":[]`, `"settingsPage":""`,
		`"folders":{"owner":false,"rename":"","icon":"","iconSources":[],"remove":""}`,
	} {
		assert.Contains(t, string(body), want)
	}
}

func TestContributionsViewMapsEverySurface(t *testing.T) {
	t.Parallel()
	view := contribution.New(fakeSource{}, fakeSource{}).Contributions()

	rich := view.Extensions[1]
	assert.Equal(t, contributionview.IDETab{ID: "t", Title: "T", Entry: "e", When: []string{}}, rich.IDETabs[0])
	assert.Equal(t, []string{}, rich.Commands[0].When, "when is always an array on the wire")
	assert.Equal(t, contributionview.View{ID: "v", Entry: "e", For: "f"}, rich.Views[0])
	assert.Equal(t, []string{"p"}, rich.Modals[0].Params)
	assert.Equal(t, "m", rich.Commands[0].Opens.Modal)
	assert.Equal(t, "fresh", rich.Actions[0].Opens.NewThread.Mode)
	assert.Equal(t, "Dir", rich.Actions[0].Input.Directory.Title)
	assert.True(t, rich.Actions[0].Confirm.Destructive)
	assert.Equal(t, newthread.Flow{ID: "new", Question: "What?", Submit: true, Badge: &newthread.Badge{Icon: "star", Label: "New"}}, rich.Flows[0])
	assert.Equal(t, contributionview.Shortcut{When: []string{}, Show: []string{"tabs.openFile"}}, rich.Shortcuts[0])
}

func TestContributionsViewNeverCarriesTheInstructions(t *testing.T) {
	t.Parallel()
	view := contribution.New(fakeSource{}, fakeSource{}).Contributions()

	body, err := json.Marshal(view)

	require.NoError(t, err)
	assert.NotContains(t, string(body), "flows/secret.md")
}

func TestContributionsViewNestsTheDirectoryAnActionAsksFor(t *testing.T) {
	t.Parallel()
	view := contribution.New(fakeSource{}, fakeSource{}).Contributions()

	body, err := json.Marshal(view.Extensions[1].Actions[0].Input)

	require.NoError(t, err)
	assert.JSONEq(t, `{"directory":{"title":"Dir","submit":"Go"}}`, string(body))
}

func TestContributionsViewCarriesTheFoldersDeclaration(t *testing.T) {
	t.Parallel()
	view := contribution.New(fakeSource{}, fakeSource{}).Contributions()

	body, err := json.Marshal(view.Extensions[1].Folders)

	require.NoError(t, err)
	assert.JSONEq(t, `{"owner":true,"rename":"git.rename","icon":"git.change-icon","iconSources":[{"id":"forge","label":"GitHub","icon":"star"}],"remove":"git.remove"}`, string(body))
}

func TestSafeModeView(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		safe shape.SafeMode
		want extensionview.SafeModeView
	}{
		{name: "normal boot", want: extensionview.SafeModeView{Blamed: []string{}}},
		{name: "blamed ids", safe: shape.SafeMode{Active: true, Blamed: []domainextension.ID{"git", "demo"}}, want: extensionview.SafeModeView{Active: true, Blamed: []string{"git", "demo"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			reads := contribution.New(fakeSource{safe: tc.safe}, fakeSource{safe: tc.safe})

			assert.Equal(t, tc.want, reads.SafeMode())
		})
	}
}
