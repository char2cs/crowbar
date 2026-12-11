package slot_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestPullOrdersOwnerFirstAndCallsEachExtensionOnce(t *testing.T) {
	tests := []struct {
		name      string
		folder    string
		want      []domain.ExtensionID
		ownerKeys []string
	}{
		{"owned folder puts its owner first", repoDir, []domain.ExtensionID{repoExt, flowExt, otherExt}, []string{repoKey, "", ""}},
		{"user folder has no owner footer", notesDir, []domain.ExtensionID{flowExt, repoExt, otherExt}, []string{"", "", ""}},
		{"space level has no owner footer", "", []domain.ExtensionID{flowExt, repoExt, otherExt}, []string{"", "", ""}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, readyAnswers(t), &fakeClock{})

			got, err := r.flow.Pull(t.Context(), slot.Query{Space: spaceID, Folder: tc.folder, Mode: "import"})

			require.NoError(t, err)
			require.Equal(t, tc.want, extensionsOf(got))
			require.ElementsMatch(t, []string{
				"repo-owner@new-thread.footer",
				"flow@new-thread.footer",
				"other@new-thread.footer",
			}, r.caller.called())
			requireCalls(t, r.caller, got, tc.folder, tc.ownerKeys)
		})
	}
}

func requireCalls(
	t *testing.T,
	caller *fakeCaller,
	got []slot.Contribution,
	folder string,
	ownerKeys []string,
) {
	t.Helper()
	for index, one := range got {
		call := caller.calledWith(one.Extension)
		require.Equal(t, slot.StatusReady, one.Status)
		require.Equal(t, slot.ModeImport, call.Mode)
		require.Equal(t, folder, call.Folder)
		require.Equal(t, ownerKeys[index], call.OwnerKey)
	}
}

func TestPullSkipsOwnerThatDoesNotContribute(t *testing.T) {
	caller := newCaller(readyAnswers(t))
	extensions := fakeExtensions{
		contributors: []domain.ExtensionID{flowExt},
		submits:      map[domain.ExtensionID]string{flowExt: "flow.go"},
	}
	flow := slot.New(fakeFolders{tree: sampleTree(t)}, extensions, caller, fakeSignals{}, &fakeRevisions{}, &fakeClock{})

	got, err := flow.Pull(t.Context(), slot.Query{Space: spaceID, Folder: repoDir, Mode: "new"})

	require.NoError(t, err)
	require.Equal(t, []domain.ExtensionID{flowExt}, extensionsOf(got))
	require.Equal(t, []string{"flow@new-thread.footer"}, caller.called())
}

func TestPullRefusesWhatItCannotPlan(t *testing.T) {
	tests := []struct {
		name       string
		folders    fakeFolders
		extensions fakeExtensions
		folder     string
		wantErr    error
	}{
		{"unknown folder", fakeFolders{tree: domainfolder.Empty(spaceID)}, fakeExtensions{}, "gone", slot.ErrUnknownFolder},
		{"tree read failure", fakeFolders{err: errBoom}, fakeExtensions{}, repoDir, errBoom},
		{"contributor list failure", fakeFolders{}, fakeExtensions{err: errBoom}, "", errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			caller := newCaller(nil)
			flow := slot.New(tc.folders, tc.extensions, caller, fakeSignals{}, &fakeRevisions{}, &fakeClock{})

			got, err := flow.Pull(t.Context(), slot.Query{Space: spaceID, Folder: tc.folder, Mode: "new"})

			require.ErrorIs(t, err, tc.wantErr)
			require.Nil(t, got)
			require.Empty(t, caller.called())
		})
	}
}
