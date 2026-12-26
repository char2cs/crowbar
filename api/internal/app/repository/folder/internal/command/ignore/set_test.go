package ignore_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/ignore"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func setIgnoreOf(
	t *testing.T,
	change func(*ignore.Set),
) (
	cmd ignore.Set,
) {
	t.Helper()
	cmd = ignore.Set{
		Space:    TestSpace,
		Owner:    ExtensionOwner(t, "git"),
		ID:       "repo",
		Patterns: []string{"build/", "!/.git/"},
		Paths:    AllowedPaths{"/src/crowbar": true},
	}
	change(&cmd)
	return cmd
}

func TestSetIgnorePatterns_ReplacesTheListAndRaisesNoRev(t *testing.T) {
	current := OwnedFixture(t)

	got := Applied(t, setIgnoreOf(t, func(c *ignore.Set) { c.Patterns = []string{"dist/"} }), &current)

	assert.Equal(t, map[string][]string{"repo": {"dist/"}}, got.Ignore)
	assert.Equal(t, current.Folders, got.Folders)
}

func TestSetIgnorePatterns_AnEmptyListClearsThePatterns(t *testing.T) {
	current := OwnedFixture(t)

	got := Applied(t, setIgnoreOf(t, func(c *ignore.Set) { c.Patterns = nil }), &current)

	assert.Empty(t, got.Ignore)
}

func TestSetIgnorePatterns_AnEmptyListClearsAFolderWithNoPath(t *testing.T) {
	current := OwnedFixture(t)
	current.Folders[0].Path = ""

	got := Applied(t, setIgnoreOf(t, func(c *ignore.Set) { c.Patterns = nil }), &current)

	assert.Empty(t, got.Ignore)
}

func TestSetIgnorePatterns_TheListIsCopiedNotShared(t *testing.T) {
	current := OwnedFixture(t)
	cmd := setIgnoreOf(t, func(*ignore.Set) {})

	got := Applied(t, cmd, &current)
	cmd.Patterns[0] = "changed"

	assert.Equal(t, "build/", got.Ignore["repo"][0])
}

func TestSetIgnorePatterns_Refusals(t *testing.T) {
	current := OwnedFixture(t)
	noPath := OwnedFixture(t)
	noPath.Folders[0].Path = ""
	tests := []struct {
		name   string
		change func(*ignore.Set)
		want   problem.Code
	}{
		{"unknown folder", func(c *ignore.Set) { c.ID = "nope" }, problem.NotFound},
		{"another owner", func(c *ignore.Set) { c.Owner = ExtensionOwner(t, "flow") }, problem.Forbidden},
		{"the user", func(c *ignore.Set) { c.Owner = folder.UserOwner() }, problem.Forbidden},
		{"path not reachable", func(c *ignore.Set) { c.Paths = AllowedPaths{} }, problem.Forbidden},
		{"no path checker", func(c *ignore.Set) { c.Paths = nil }, problem.Forbidden},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			RefusedWith(t, setIgnoreOf(t, tc.change), &current, tc.want)
		})
	}
	t.Run("folder with no path", func(t *testing.T) {
		RefusedWith(t, setIgnoreOf(t, func(*ignore.Set) {}), &noPath, problem.Forbidden)
	})
}

func TestSetIgnorePatterns_ARefusedPushKeepsThePreviousList(t *testing.T) {
	current := OwnedFixture(t)
	tooMany := make([]string, 1001)

	got := setIgnoreOf(t, func(c *ignore.Set) { c.Patterns = tooMany }).EmitEvent(&current)

	assert.Equal(t, current.Ignore, got.Ignore)
}

func TestSetIgnorePatterns_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := ignore.Set{Space: TestSpace}

	assert.Equal(t, TestSpace, cmd.AggregateID())
	assert.Equal(t, "folder.ignore-set."+TestSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}
