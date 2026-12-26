package courier_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/courier"
	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/courier/collection"
	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/inquiry"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func TestPullOrdersOwnerFirstAndCallsEachExtensionOnce(t *testing.T) {
	tests := []struct {
		name      string
		folder    string
		want      []extension.ID
		ownerKeys []string
	}{
		{"owned folder puts its owner first", repoDir, []extension.ID{repoExt, flowExt, otherExt}, []string{repoKey, "", ""}},
		{"user folder has no owner footer", notesDir, []extension.ID{flowExt, repoExt, otherExt}, []string{"", "", ""}},
		{"space level has no owner footer", "", []extension.ID{flowExt, repoExt, otherExt}, []string{"", "", ""}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, readyAnswers(t), &fakeClock{})

			got, err := r.flow.Pull(t.Context(), inquiry.Query{Space: spaceID, Folder: tc.folder, Mode: "import"})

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
	got []collection.Contribution,
	folder string,
	ownerKeys []string,
) {
	t.Helper()
	for index, one := range got {
		call := caller.calledWith(one.Extension)
		require.Equal(t, collection.StatusReady, one.Status)
		require.Equal(t, inquiry.ModeImport, call.Mode)
		require.Equal(t, folder, call.Folder)
		require.Equal(t, ownerKeys[index], call.OwnerKey)
	}
}

func TestPullSkipsOwnerThatDoesNotContribute(t *testing.T) {
	caller := newCaller(readyAnswers(t))
	extensions := fakeExtensions{
		contributors: []extension.ID{flowExt},
		submits:      map[extension.ID]string{flowExt: "flow.go"},
	}
	flow := courier.New(fakeFolders{tree: sampleTree(t)}, extensions, caller, fakeSignals{}, &fakeRevisions{}, &fakeClock{})

	got, err := flow.Pull(t.Context(), inquiry.Query{Space: spaceID, Folder: repoDir, Mode: "new"})

	require.NoError(t, err)
	require.Equal(t, []extension.ID{flowExt}, extensionsOf(got))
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
		{"unknown folder", fakeFolders{tree: tree.Empty(spaceID)}, fakeExtensions{}, "gone", inquiry.ErrUnknownFolder},
		{"tree read failure", fakeFolders{err: errBoom}, fakeExtensions{}, repoDir, errBoom},
		{"contributor list failure", fakeFolders{}, fakeExtensions{err: errBoom}, "", errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			caller := newCaller(nil)
			flow := courier.New(tc.folders, tc.extensions, caller, fakeSignals{}, &fakeRevisions{}, &fakeClock{})

			got, err := flow.Pull(t.Context(), inquiry.Query{Space: spaceID, Folder: tc.folder, Mode: "new"})

			require.ErrorIs(t, err, tc.wantErr)
			require.Nil(t, got)
			require.Empty(t, caller.called())
		})
	}
}

func TestPullAcceptsKnownModes(t *testing.T) {
	tests := []struct {
		name string
		mode string
		want inquiry.Mode
	}{
		{"new", "new", inquiry.ModeNew},
		{"import", "import", inquiry.ModeImport},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, readyAnswers(t), &fakeClock{})

			got, err := r.flow.Pull(t.Context(), inquiry.Query{Space: spaceID, Mode: tc.mode})

			require.NoError(t, err)
			require.Len(t, got, 3)
			require.Equal(t, tc.want, r.caller.calledWith(flowExt).Mode)
		})
	}
}

func TestPullRefusesUnknownModes(t *testing.T) {
	tests := []struct {
		name string
		mode string
	}{
		{"unknown", "fork"},
		{"empty", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, readyAnswers(t), &fakeClock{})

			got, err := r.flow.Pull(t.Context(), inquiry.Query{Space: spaceID, Mode: tc.mode})

			require.ErrorIs(t, err, inquiry.ErrUnknownMode)
			require.Equal(t, problem.InvalidArgument, inquiry.ErrUnknownMode.Code)
			require.Nil(t, got)
			require.Empty(t, r.caller.called())
		})
	}
}
