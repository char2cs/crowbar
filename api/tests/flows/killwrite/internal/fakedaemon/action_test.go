package fakedaemon

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAction_ChangesFoldersByActionID(t *testing.T) {
	tests := []struct {
		name  string
		flags []string
		body  string
		want  []string
	}{
		{name: "create adds the extension folder", body: `{"id":"workflow.create","spaceId":"s"}`, want: []string{"keep", "wt", "git-s"}},
		{name: "create can be skipped", flags: []string{FlagNoFolder}, body: `{"id":"workflow.create","spaceId":"s"}`, want: []string{"keep", "wt"}},
		{name: "add repo", body: `{"id":"git.add-repo","spaceId":"s"}`, want: []string{"keep", "wt", repoID}},
		{name: "add repo can be skipped", flags: []string{FlagNoRepo}, body: `{"id":"git.add-repo","spaceId":"s"}`, want: []string{"keep", "wt"}},
		{name: "remove drops the git folders", body: `{"id":"git.remove-done","spaceId":"s"}`, want: []string{"keep"}},
		{name: "discard drops one folder", body: `{"id":"git.discard-done","spaceId":"s","folderId":"keep"}`, want: []string{"wt"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := newDaemon(t, tc.flags...)
			d.store.state.Spaces = []*fakeSpace{{ID: "s", Folders: []fakeFolder{{ID: "keep"}, {ID: "wt", Owner: gitOwner}}}}

			recorder := call(t, d, http.MethodPost, "/v1/ext/git/action", tc.body)

			require.Equal(t, http.StatusOK, recorder.Code)
			require.Equal(t, tc.want, folderIDs(d.store.state.Spaces[0].Folders))
		})
	}
}

func folderIDs(
	folders []fakeFolder,
) (
	ids []string,
) {
	for _, folder := range folders {
		ids = append(ids, folder.ID)
	}
	return ids
}
