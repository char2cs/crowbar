package ignore_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/ignore"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func setIgnoreOf(
	t *testing.T,
	change func(*ignore.IgnoreSet),
) (
	cmd ignore.IgnoreSet,
) {
	t.Helper()
	cmd = ignore.IgnoreSet{
		Space:    spy.TestSpace,
		Owner:    spy.ExtensionOwner(t, "git"),
		ID:       "repo",
		Patterns: []string{"build/", "!/.git/"},
		Paths:    spy.AllowedPaths{"/src/crowbar": true},
	}
	change(&cmd)
	return cmd
}

func TestSetIgnorePatterns_ReplacesTheListAndRaisesNoRev(t *testing.T) {
	current := spy.OwnedFixture(t)

	got := spy.Applied(t, setIgnoreOf(t, func(c *ignore.IgnoreSet) { c.Patterns = []string{"dist/"} }), &current)

	assert.Equal(t, map[string][]string{"repo": {"dist/"}}, got.Ignore)
	assert.Equal(t, current.Folders, got.Folders)
}

func TestSetIgnorePatterns_AnEmptyListClearsThePatterns(t *testing.T) {
	current := spy.OwnedFixture(t)

	got := spy.Applied(t, setIgnoreOf(t, func(c *ignore.IgnoreSet) { c.Patterns = nil }), &current)

	assert.Empty(t, got.Ignore)
}

func TestSetIgnorePatterns_AnEmptyListClearsAFolderWithNoPath(t *testing.T) {
	current := spy.OwnedFixture(t)
	current.Folders[0].Path = ""

	got := spy.Applied(t, setIgnoreOf(t, func(c *ignore.IgnoreSet) { c.Patterns = nil }), &current)

	assert.Empty(t, got.Ignore)
}

func TestSetIgnorePatterns_TheListIsCopiedNotShared(t *testing.T) {
	current := spy.OwnedFixture(t)
	cmd := setIgnoreOf(t, func(*ignore.IgnoreSet) {})

	got := spy.Applied(t, cmd, &current)
	cmd.Patterns[0] = "changed"

	assert.Equal(t, "build/", got.Ignore["repo"][0])
}

func TestSetIgnorePatterns_Refusals(t *testing.T) {
	current := spy.OwnedFixture(t)
	noPath := spy.OwnedFixture(t)
	noPath.Folders[0].Path = ""
	tests := []struct {
		name   string
		change func(*ignore.IgnoreSet)
		want   problem.Code
	}{
		{"unknown folder", func(c *ignore.IgnoreSet) { c.ID = "nope" }, problem.NotFound},
		{"another owner", func(c *ignore.IgnoreSet) { c.Owner = spy.ExtensionOwner(t, "flow") }, problem.Forbidden},
		{"the user", func(c *ignore.IgnoreSet) { c.Owner = folder.UserOwner() }, problem.Forbidden},
		{"path not reachable", func(c *ignore.IgnoreSet) { c.Paths = spy.AllowedPaths{} }, problem.Forbidden},
		{"no path checker", func(c *ignore.IgnoreSet) { c.Paths = nil }, problem.Forbidden},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			spy.RefusedWith(t, setIgnoreOf(t, tc.change), &current, tc.want)
		})
	}
	t.Run("folder with no path", func(t *testing.T) {
		spy.RefusedWith(t, setIgnoreOf(t, func(*ignore.IgnoreSet) {}), &noPath, problem.Forbidden)
	})
}

func TestSetIgnorePatterns_ARefusedPushKeepsThePreviousList(t *testing.T) {
	current := spy.OwnedFixture(t)
	tooMany := make([]string, 1001)

	got := setIgnoreOf(t, func(c *ignore.IgnoreSet) { c.Patterns = tooMany }).EmitEvent(&current)

	assert.Equal(t, current.Ignore, got.Ignore)
}

func TestSetIgnorePatterns_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := ignore.IgnoreSet{Space: spy.TestSpace}

	assert.Equal(t, spy.TestSpace, cmd.AggregateID())
	assert.Equal(t, "folder.ignore-set."+spy.TestSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}
