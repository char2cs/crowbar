package extension_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

func TestContributionsCarryTheStreamCursor(t *testing.T) {
	tests := []struct {
		name     string
		snapshot model.ContributionsView
		want     []string
	}{
		{
			name:     "empty registry still answers a cursor",
			snapshot: model.ContributionsView{Cursor: 9, Extensions: []model.ExtensionContributionsView{}},
			want:     []string{`"cursor":9`, `"extensions":[]`},
		},
		{
			name:     "entry carries camelCase surfaces",
			snapshot: gitSnapshot(),
			want: []string{
				`"cursor":3`, `"id":"git"`, `"name":"Git"`, `"uiDigest":"abc"`, `"slots":["git.badge"]`,
				`"ideTabs":[{"id":"tab","title":"Git","icon":"","entry":"e.html","when":""}]`,
				`"confirmLabel":"Go"`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			r.reader.snapshot = tt.snapshot

			rec := r.serve(t, http.MethodGet, "/extensions/contributions", "")

			require.Equal(t, http.StatusOK, rec.Code)
			requireContainsAll(t, rec.Body.String(), tt.want)
		})
	}
}

func gitSnapshot() model.ContributionsView {
	return model.ContributionsView{Cursor: 3, Extensions: []model.ExtensionContributionsView{{
		ID: "git", Name: "Git", UIDigest: "abc", Slots: []string{"git.badge"},
		IDETabs: []model.ContributionIDETab{{ID: "tab", Title: "Git", Entry: "e.html"}},
		Actions: []model.ContributionAction{{ID: "a", Confirm: &model.ContributionConfirm{ConfirmLabel: "Go"}}},
	}}}
}

func requireContainsAll(
	t *testing.T,
	body string,
	fragments []string,
) {
	t.Helper()
	for _, fragment := range fragments {
		require.Contains(t, body, fragment)
	}
}
