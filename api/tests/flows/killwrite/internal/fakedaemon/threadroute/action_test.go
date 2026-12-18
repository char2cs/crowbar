package threadroute_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/daemontest"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/flags"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/model"
)

func TestAction_ChangesFoldersByActionID(t *testing.T) {
	tests := []struct {
		name  string
		flags []string
		body  string
		want  []string
	}{
		{name: "create adds the extension folder", body: `{"id":"workflow.create","spaceId":"s"}`, want: []string{"keep", "wt", "git-s"}},
		{name: "create can be skipped", flags: []string{flags.NoFolder}, body: `{"id":"workflow.create","spaceId":"s"}`, want: []string{"keep", "wt"}},
		{name: "add repo", body: `{"id":"git.add-repo","spaceId":"s"}`, want: []string{"keep", "wt", "repo"}},
		{name: "add repo can be skipped", flags: []string{flags.NoRepo}, body: `{"id":"git.add-repo","spaceId":"s"}`, want: []string{"keep", "wt"}},
		{name: "remove drops the git folders", body: `{"id":"git.remove-done","spaceId":"s"}`, want: []string{"keep"}},
		{name: "discard drops one folder", body: `{"id":"git.discard-done","spaceId":"s","folderId":"keep"}`, want: []string{"wt"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := daemontest.New(t, tc.flags...)
			d.Store.State.Spaces = []*model.Space{{ID: "s", Folders: []model.Folder{{ID: "keep"}, {ID: "wt", Owner: "git"}}}}

			recorder := daemontest.Call(t, handler(d), http.MethodPost, "/v1/ext/git/action", tc.body)

			require.Equal(t, http.StatusOK, recorder.Code)
			require.Equal(t, tc.want, folderIDs(d.Store.State.Spaces[0].Folders))
		})
	}
}

func folderIDs(
	folders []model.Folder,
) (
	ids []string,
) {
	for _, folder := range folders {
		ids = append(ids, folder.ID)
	}
	return ids
}
