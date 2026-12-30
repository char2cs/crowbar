package tree_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension/threadflow"
	"github.com/char2cs/crowbar/api/internal/domain/folder/option"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func updateOf(
	t *testing.T,
	current tree.Tree,
	id string,
) tree.Update {
	t.Helper()
	stored, found := current.Folder(id)
	require.True(t, found)
	return tree.Update{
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
	current tree.Tree,
	id string,
	change func(*tree.Update),
) tree.Tree {
	t.Helper()
	update := updateOf(t, current, id)
	change(&update)
	next, err := current.Update(id, update)
	require.NoError(t, err)
	return next
}

func TestUpdate_ReplacesWhatTheOwnerWrites(t *testing.T) {
	current := fixture(t)
	before, _ := current.Folder("wt-b")

	got := applied(t, current, "wt-b", func(u *tree.Update) {
		u.Path = "/wt/b"
		u.Style = style.Style{Icon: "git-branch", TitleFrom: style.TitleFromLabel, Font: style.FontMono, Label: "feat-b", Subtext: "main"}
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

	got := applied(t, detached, "wt-b", func(*tree.Update) {})

	stored, _ := got.Folder("wt-b")
	assert.False(t, stored.Detached)
}

func TestUpdate_StaleRevisionIsRejected(t *testing.T) {
	current := fixture(t)
	update := updateOf(t, current, "wt-b")
	update.Rev--

	_, err := current.Update("wt-b", update)

	requireCode(t, problem.InvalidArgument, err)
	assert.Equal(t, "stale", problem.Of(err).Message)
}

func TestUpdate_ForThreadIsWrittenOnce(t *testing.T) {
	current := applied(t, fixture(t), "wt-b", func(u *tree.Update) { u.ForThread = "t-a" })

	kept := applied(t, current, "wt-b", func(u *tree.Update) { u.ForThread = "" })
	same := applied(t, current, "wt-b", func(u *tree.Update) { u.ForThread = "t-a" })
	_, err := current.Update("wt-b", withForThread(updateOf(t, current, "wt-b"), "t-notes"))

	first, _ := current.Folder("wt-b")
	keptFolder, _ := kept.Folder("wt-b")
	sameFolder, _ := same.Folder("wt-b")
	assert.Equal(t, thread.ID("t-a"), first.ForThread())
	assert.Equal(t, thread.ID("t-a"), keptFolder.ForThread(), "an upsert without it keeps it")
	assert.Equal(t, thread.ID("t-a"), sameFolder.ForThread(), "naming the same thread is a no-op")
	requireCode(t, problem.Conflict, err)
}

func withForThread(
	update tree.Update,
	threadID thread.ID,
) tree.Update {
	update.ForThread = threadID
	return update
}

func TestUpdate_APathIsFixedOnceItHoldsThreads(t *testing.T) {
	current := applied(t, fixture(t), "wt-a", func(u *tree.Update) { u.Path = "/wt/a" })
	otherwise := applied(t, fixture(t), "wt-b", func(u *tree.Update) { u.Path = "/wt/b" })

	again := applied(t, current, "wt-a", func(u *tree.Update) { u.Path = "/wt/a" })
	_, changed := current.Update("wt-a", withPath(updateOf(t, current, "wt-a"), "/wt/other"))
	_, cleared := current.Update("wt-a", withPath(updateOf(t, current, "wt-a"), ""))
	moved := applied(t, otherwise, "wt-b", func(u *tree.Update) { u.Path = "/wt/b2" })

	first, _ := current.Folder("wt-a")
	assert.Equal(t, "/wt/a", first.Path, "a first path is allowed while it holds threads")
	requireCode(t, problem.Conflict, changed)
	requireCode(t, problem.Conflict, cleared)
	rewritten, _ := again.Folder("wt-a")
	assert.Equal(t, "/wt/a", rewritten.Path)
	free, _ := moved.Folder("wt-b")
	assert.Equal(t, "/wt/b2", free.Path, "a folder with no threads may change its path")
}

func withPath(
	update tree.Update,
	path string,
) tree.Update {
	update.Path = path
	return update
}

func TestUpdate_ReparentsToTheEndOfTheNewLevel(t *testing.T) {
	got := applied(t, fixture(t), "wt-b", func(u *tree.Update) { u.Parent = "u-in" })

	assert.Equal(t, []string{"t-in", "wt-b"}, ids(got.Children("u-in")))
	assert.Equal(t, []string{"wt-a", "u-in"}, ids(got.Children("repo")))
	assert.Equal(t, []int{0, 2}, ordersOf(got.Children("repo")), "the level a row leaves keeps its numbers")
	requireDense(t, got, "u-in")
}

func TestUpdate_Refused(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		change  func(*tree.Update)
		wantErr problem.Code
	}{
		{"unknown font", "wt-b", func(u *tree.Update) { u.Style.Font = "serif" }, problem.InvalidArgument},
		{"unknown title source", "wt-b", func(u *tree.Update) { u.Style.TitleFrom = "name" }, problem.InvalidArgument},
		{"unknown parent", "wt-b", func(u *tree.Update) { u.Parent = "nowhere" }, problem.NotFound},
		{"under a thread", "wt-b", func(u *tree.Update) { u.Parent = "t-a" }, problem.TreeNotAContainer},
		{"under its own descendant", "repo", func(u *tree.Update) { u.Parent = "wt-a" }, problem.TreeCycle},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			current := fixture(t)
			update := updateOf(t, current, tc.id)
			tc.change(&update)

			_, err := current.Update(tc.id, update)

			requireCode(t, tc.wantErr, err)
		})
	}
}

func TestUpdate_UnknownFolder(t *testing.T) {
	_, err := fixture(t).Update("nowhere", tree.Update{})

	requireCode(t, problem.NotFound, err)
}

func TestRename(t *testing.T) {
	current := fixture(t)
	before, _ := current.Folder("u-ideas")

	got, err := current.Rename("u-ideas", " Spikes ")

	require.NoError(t, err)
	renamed, _ := got.Folder("u-ideas")
	assert.Equal(t, "Spikes", renamed.Style.Label)
	assert.Equal(t, before.Rev+1, renamed.Rev)
	assert.Equal(t, "u-ideas", before.Style.Label, "the receiver is not changed")
}

func TestRename_Refused(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		label   string
		wantErr problem.Code
	}{
		{"unknown folder", "nowhere", "x", problem.NotFound},
		{"blank name", "u-ideas", "  ", problem.InvalidArgument},
		{"an owned folder", "repo", "x", problem.Forbidden},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := fixture(t).Rename(tc.id, tc.label)

			requireCode(t, tc.wantErr, err)
		})
	}
}

func TestStyle_AcceptedOnWrite(t *testing.T) {
	tests := []struct {
		name  string
		style style.Style
	}{
		{"empty", style.Style{}},
		{"thread title in the heading font", style.Style{TitleFrom: style.TitleFromThread, Font: style.FontHeading}},
		{"label title in the mono font", style.Style{TitleFrom: style.TitleFromLabel, Font: style.FontMono}},
		{"an image icon", style.Style{Icon: "image:0123abcd", Font: style.FontText}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			current := fixture(t)
			update := updateOf(t, current, "wt-b")
			update.Style = tc.style

			_, err := current.Update("wt-b", update)

			require.NoError(t, err)
		})
	}
}

func TestStyle_RefusedOnWrite(t *testing.T) {
	tests := []struct {
		name  string
		style style.Style
	}{
		{"unknown title source", style.Style{TitleFrom: "name"}},
		{"unknown font", style.Style{Font: "serif"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			current := fixture(t)
			update := updateOf(t, current, "wt-b")
			update.Style = tc.style

			_, err := current.Update("wt-b", update)

			require.Error(t, err)
			requireCode(t, problem.InvalidArgument, err)
		})
	}
}

func TestSetOptions_StoresThemAndRaisesTheRevision(t *testing.T) {
	current := fixture(t)
	before, _ := current.Folder("wt-a")
	options := option.Options{
		NewestFirst: true,
		Folded:      true,
		Fixed:       true,
		Attention:   option.AttentionWaiting,
		Flow:        threadflow.Ref{Extension: "flow", ID: "change"},
	}

	got, err := current.SetOptions("wt-a", options)

	require.NoError(t, err)
	stored, _ := got.Folder("wt-a")
	assert.Equal(t, options, stored.Options)
	assert.Equal(t, before.Rev+1, stored.Rev)
}

func TestSetOptions_TheSameOnesChangeNothing(t *testing.T) {
	current, err := fixture(t).SetOptions("wt-a", option.Options{Folded: true})
	require.NoError(t, err)

	got, err := current.SetOptions("wt-a", option.Options{Folded: true})

	require.NoError(t, err)
	assert.Equal(t, current.Folders(), got.Folders())
}

func TestSetOptions_Refused(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		options option.Options
		want    problem.Code
	}{
		{"an unknown row", "nowhere", option.Options{}, problem.NotFound},
		{"an unknown attention", "wt-a", option.Options{Attention: "loud"}, problem.InvalidArgument},
		{"a flow without its extension", "wt-a", option.Options{Flow: threadflow.Ref{ID: "change"}}, problem.InvalidArgument},
		{"a flow without its id", "wt-a", option.Options{Flow: threadflow.Ref{Extension: "flow"}}, problem.InvalidArgument},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := fixture(t).SetOptions(tc.id, tc.options)

			requireCode(t, tc.want, err)
		})
	}
}

func TestUpdate_KeepsARowsOptions(t *testing.T) {
	current, err := fixture(t).SetOptions("wt-b", option.Options{Fixed: true})
	require.NoError(t, err)

	got, err := current.Update("wt-b", updateOf(t, current, "wt-b"))

	require.NoError(t, err)
	stored, _ := got.Folder("wt-b")
	assert.Equal(t, option.Options{Fixed: true}, stored.Options)
}

func TestUpdate_ARowArrivingUnderANewestFirstRowGoesOnTop(t *testing.T) {
	current, err := fixture(t).SetOptions("repo", option.Options{NewestFirst: true})
	require.NoError(t, err)
	update := updateOf(t, current, "u-deep")
	update.Parent = "repo"

	got, err := current.Update("u-deep", update)

	require.NoError(t, err)
	assert.Equal(t, "u-deep", ids(got.Children("repo"))[0])
}

func TestUpdate_ARowBeingRemovedIsNotReparented(t *testing.T) {
	current, err := fixture(t).MarkRemoving("u-ideas")
	require.NoError(t, err)
	update := updateOf(t, current, "u-deep")
	update.Parent = noParent

	_, err = current.Update("u-deep", update)

	requireCode(t, problem.Conflict, err)
}
