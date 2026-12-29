package extensionview_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/contributioncatalog"
	"github.com/char2cs/crowbar/api/internal/app/model/contributionview"
	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
	"github.com/char2cs/crowbar/api/internal/app/model/extensionview/activityview"
)

const bare = `{"id":"git","desired":"","state":"","version":"","digest":"","installId":"","author":"","adds":null,"tools":null}`

func TestViewJSON(t *testing.T) {
	tests := []struct {
		name string
		view extensionview.View
		want string
	}{
		{"nothing filled adds no field", extensionview.View{ID: "git"}, bare},
		{
			"every new field",
			extensionview.View{
				ID:          "git",
				Description: "Branches.",
				Facts: &activityview.Facts{Title: "Programs", Rows: []activityview.Fact{
					{Label: "Git", Value: "2.54.0", Tone: "positive"},
					{Label: "GitHub CLI", Value: "Signed out", Tone: "warning", Note: "Run gh auth login"},
				}},
				Status:    []activityview.StatusLine{{Tone: "warning", Text: "offline"}},
				LeftOutBy: []activityview.AgentLimit{{Agent: "Hermes", Extensions: 15}},
				Outcome:   "awaiting-review",
				Staged: &extensionview.StagedView{
					Version:   "2.0.0",
					Adds:      []extensionview.Add{{Kind: "tool", Title: "Branches"}},
					Tools:     []extensionview.Tool{{Name: "branch_out", Description: "new branch"}},
					Grants:    []string{"secret"},
					Templates: []string{"feature"},
				},
				Stopped:       []activityview.StoppedJob{{Name: "fs.changed in /one", Reason: "out of CPU time"}},
				NeedsKeychain: true,
				SettingsDeclaration: &contributioncatalog.SettingsDeclaration{
					Settings:     []contributionview.Setting{},
					SettingsPage: "ui/index.html#settings",
				},
			},
			`{"id":"git","desired":"","state":"","version":"","digest":"","installId":"","author":"","adds":null,"tools":null,
			"description":"Branches.","facts":{"title":"Programs","rows":[{"label":"Git","value":"2.54.0","tone":"positive"},
			{"label":"GitHub CLI","value":"Signed out","tone":"warning","note":"Run gh auth login"}]},
			"status":[{"tone":"warning","text":"offline"}],"leftOutBy":[{"agent":"Hermes","extensions":15}],"outcome":"awaiting-review",
			"staged":{"version":"2.0.0","adds":[{"kind":"tool","title":"Branches"}],
			"tools":[{"name":"branch_out","description":"new branch"}],"grants":["secret"],"templates":["feature"]},
			"stopped":[{"name":"fs.changed in /one","reason":"out of CPU time"}],"needsKeychain":true,"settings":[],"settingsPage":"ui/index.html#settings"}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.Marshal(tc.view)

			require.NoError(t, err)
			assert.JSONEq(t, tc.want, string(got))
		})
	}
}
