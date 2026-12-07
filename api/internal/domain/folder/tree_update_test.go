package folder_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func updateOf(
	t *testing.T,
	tree folder.Tree,
	id string,
) folder.Update {
	t.Helper()
	stored, found := tree.Folder(id)
	require.True(t, found)
	return folder.Update{
		Rev:       stored.Rev,
		Parent:    stored.Parent,
		Path:      stored.Path,
		Style:     stored.Style,
		State:     stored.State,
		ForThread: stored.ForThread(),
	}
}

func applied(
	t *testing.T,
	tree folder.Tree,
	id string,
	change func(*folder.Update),
) folder.Tree {
	t.Helper()
	update := updateOf(t, tree, id)
	change(&update)
	next, err := tree.Update(id, update)
	require.NoError(t, err)
	return next
}

func TestUpdate_ReplacesWhatTheOwnerWrites(t *testing.T) {
	tree := fixture(t)
	before, _ := tree.Folder("wt-b")

	got := applied(t, tree, "wt-b", func(u *folder.Update) {
		u.Path = "/wt/b"
		u.Style = folder.Style{Icon: "git-branch", TitleFrom: folder.TitleFromLabel, Font: folder.FontMono, Label: "feat-b", Subtext: "main"}
		u.State = folder.Busy("op-1")
	})

	stored, _ := got.Folder("wt-b")
	assert.Equal(t, "/wt/b", stored.Path)
	assert.Equal(t, "feat-b", stored.Style.Label)
	assert.Equal(t, folder.Busy("op-1"), stored.State)
	assert.Equal(t, before.Rev+1, stored.Rev)
	assert.Equal(t, before.Owner(), stored.Owner())
	assert.Equal(t, before.OwnerKey, stored.OwnerKey)
}

func TestUpdate_AnUpsertDrawsADetachedFolderAgain(t *testing.T) {
	detached, err := fixture(t).Detach("wt-b")
	require.NoError(t, err)

	got := applied(t, detached, "wt-b", func(*folder.Update) {})

	stored, _ := got.Folder("wt-b")
	assert.False(t, stored.Detached)
}

func TestUpdate_StaleRevisionIsRejected(t *testing.T) {
	tree := fixture(t)
	update := updateOf(t, tree, "wt-b")
	update.Rev--

	_, err := tree.Update("wt-b", update)

	requireCode(t, problem.InvalidArgument, err)
	assert.Equal(t, "stale", problem.Of(err).Message)
}

func TestUpdate_ForThreadIsWrittenOnce(t *testing.T) {
	tree := applied(t, fixture(t), "wt-b", func(u *folder.Update) { u.ForThread = "t-a" })

	kept := applied(t, tree, "wt-b", func(u *folder.Update) { u.ForThread = "" })
	same := applied(t, tree, "wt-b", func(u *folder.Update) { u.ForThread = "t-a" })
	_, err := tree.Update("wt-b", withForThread(updateOf(t, tree, "wt-b"), "t-notes"))

	first, _ := tree.Folder("wt-b")
	keptFolder, _ := kept.Folder("wt-b")
	sameFolder, _ := same.Folder("wt-b")
	assert.Equal(t, domain.ThreadID("t-a"), first.ForThread())
	assert.Equal(t, domain.ThreadID("t-a"), keptFolder.ForThread(), "an upsert without it keeps it")
	assert.Equal(t, domain.ThreadID("t-a"), sameFolder.ForThread(), "naming the same thread is a no-op")
	requireCode(t, problem.Conflict, err)
}

func withForThread(
	update folder.Update,
	thread domain.ThreadID,
) folder.Update {
	update.ForThread = thread
	return update
}

func TestUpdate_APathIsFixedOnceItHoldsThreads(t *testing.T) {
	tree := applied(t, fixture(t), "wt-a", func(u *folder.Update) { u.Path = "/wt/a" })
	otherwise := applied(t, fixture(t), "wt-b", func(u *folder.Update) { u.Path = "/wt/b" })

	again := applied(t, tree, "wt-a", func(u *folder.Update) { u.Path = "/wt/a" })
	_, changed := tree.Update("wt-a", withPath(updateOf(t, tree, "wt-a"), "/wt/other"))
	_, cleared := tree.Update("wt-a", withPath(updateOf(t, tree, "wt-a"), ""))
	moved := applied(t, otherwise, "wt-b", func(u *folder.Update) { u.Path = "/wt/b2" })

	first, _ := tree.Folder("wt-a")
	assert.Equal(t, "/wt/a", first.Path, "a first path is allowed while it holds threads")
	requireCode(t, problem.Conflict, changed)
	requireCode(t, problem.Conflict, cleared)
	rewritten, _ := again.Folder("wt-a")
	assert.Equal(t, "/wt/a", rewritten.Path)
	free, _ := moved.Folder("wt-b")
	assert.Equal(t, "/wt/b2", free.Path, "a folder with no threads may change its path")
}

func withPath(
	update folder.Update,
	path string,
) folder.Update {
	update.Path = path
	return update
}

func TestUpdate_ReparentsToTheEndOfTheNewLevel(t *testing.T) {
	got := applied(t, fixture(t), "wt-b", func(u *folder.Update) { u.Parent = "u-in" })

	assert.Equal(t, []string{"t-in", "wt-b"}, ids(got.Children("u-in")))
	assert.Equal(t, []string{"wt-a", "u-in"}, ids(got.Children("repo")))
	requireDense(t, got, "repo")
	requireDense(t, got, "u-in")
}

func TestUpdate_Refused(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		change  func(*folder.Update)
		wantErr problem.Code
	}{
		{"unknown font", "wt-b", func(u *folder.Update) { u.Style.Font = "serif" }, problem.InvalidArgument},
		{"unknown title source", "wt-b", func(u *folder.Update) { u.Style.TitleFrom = "name" }, problem.InvalidArgument},
		{"unknown parent", "wt-b", func(u *folder.Update) { u.Parent = "nowhere" }, problem.NotFound},
		{"under a thread", "wt-b", func(u *folder.Update) { u.Parent = "t-a" }, problem.TreeNotAContainer},
		{"under its own descendant", "repo", func(u *folder.Update) { u.Parent = "wt-a" }, problem.TreeCycle},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tree := fixture(t)
			update := updateOf(t, tree, tc.id)
			tc.change(&update)

			_, err := tree.Update(tc.id, update)

			requireCode(t, tc.wantErr, err)
		})
	}
}

func TestUpdate_UnknownFolder(t *testing.T) {
	_, err := fixture(t).Update("nowhere", folder.Update{})

	requireCode(t, problem.NotFound, err)
}
