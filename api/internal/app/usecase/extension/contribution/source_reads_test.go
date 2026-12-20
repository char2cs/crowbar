package contribution_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/internal/spy"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	engine "github.com/char2cs/crowbar/api/internal/engine/extension"
)

func TestReaderServesTheRootSnapshots(t *testing.T) {
	t.Parallel()
	reads := spy.NewRig(&spy.FakeLife{}).Reads

	assert.Equal(t, uint64(7), reads.Contributions().Cursor)
	assert.Equal(t, uint64(9), reads.Catalogue().Revision)
}

func TestContributionsViewIsCamelCaseWithEmptySlices(t *testing.T) {
	t.Parallel()
	view := spy.NewRig(&spy.FakeLife{}).Reads.Contributions()

	body, err := json.Marshal(view.Extensions[0])

	require.NoError(t, err)
	for _, want := range []string{
		`"id":"bare"`, `"uiDigest":"d"`, `"ideTabs":[]`, `"views":[]`,
		`"modals":[]`, `"commands":[]`, `"actions":[]`, `"slots":[]`, `"settings":[]`, `"settingsPage":""`,
		`"folders":{"owner":false,"rename":"","icon":"","iconSources":[],"remove":""}`,
	} {
		assert.Contains(t, string(body), want)
	}
}

func TestContributionsViewMapsEverySurface(t *testing.T) {
	t.Parallel()
	view := spy.NewRig(&spy.FakeLife{}).Reads.Contributions()

	rich := view.Extensions[1]
	assert.Equal(t, model.ContributionIDETab{ID: "t", Title: "T", Entry: "e"}, rich.IDETabs[0])
	assert.Equal(t, model.ContributionView{ID: "v", Entry: "e", For: "f"}, rich.Views[0])
	assert.Equal(t, []string{"p"}, rich.Modals[0].Params)
	assert.Equal(t, "m", rich.Commands[0].Opens.Modal)
	assert.Equal(t, "fresh", rich.Actions[0].Opens.NewThread.Mode)
	assert.Equal(t, "Dir", rich.Actions[0].Input.Title)
	assert.True(t, rich.Actions[0].Confirm.Destructive)
}

func TestContributionsViewCarriesTheFoldersDeclaration(t *testing.T) {
	t.Parallel()
	view := spy.NewRig(&spy.FakeLife{}).Reads.Contributions()

	body, err := json.Marshal(view.Extensions[1].Folders)

	require.NoError(t, err)
	assert.JSONEq(t, `{"owner":true,"rename":"git.rename","icon":"git.change-icon","iconSources":[{"id":"forge","label":"GitHub","icon":"star"}],"remove":"git.remove"}`, string(body))
}

func TestSafeModeView(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		safe engine.SafeMode
		want model.SafeModeView
	}{
		{name: "normal boot", want: model.SafeModeView{Blamed: []string{}}},
		{name: "blamed ids", safe: engine.SafeMode{Active: true, Blamed: []domainextension.ID{"git", "demo"}}, want: model.SafeModeView{Active: true, Blamed: []string{"git", "demo"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			life := &spy.FakeLife{}
			reads := extension.New(life, life, life, spy.FakeReads{Safe: tc.safe}).Reads

			assert.Equal(t, tc.want, reads.SafeMode())
		})
	}
}
