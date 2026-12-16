package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func setIgnoreOf(
	t *testing.T,
	change func(*command.IgnoreSet),
) (
	cmd command.IgnoreSet,
) {
	t.Helper()
	cmd = command.IgnoreSet{
		Space:    testSpace,
		Owner:    extensionOwner(t, "git"),
		ID:       "repo",
		Patterns: []string{"build/", "!/.git/"},
		Paths:    allowedPaths{"/src/crowbar": true},
	}
	change(&cmd)
	return cmd
}

func TestSetIgnorePatterns_ReplacesTheListAndRaisesNoRev(t *testing.T) {
	current := ownedFixture(t)

	got := applied(t, setIgnoreOf(t, func(c *command.IgnoreSet) { c.Patterns = []string{"dist/"} }), &current)

	assert.Equal(t, map[string][]string{"repo": {"dist/"}}, got.Ignore)
	assert.Equal(t, current.Folders, got.Folders)
}

func TestSetIgnorePatterns_AnEmptyListClearsThePatterns(t *testing.T) {
	current := ownedFixture(t)

	got := applied(t, setIgnoreOf(t, func(c *command.IgnoreSet) { c.Patterns = nil }), &current)

	assert.Empty(t, got.Ignore)
}

func TestSetIgnorePatterns_AnEmptyListClearsAFolderWithNoPath(t *testing.T) {
	current := ownedFixture(t)
	current.Folders[0].Path = ""

	got := applied(t, setIgnoreOf(t, func(c *command.IgnoreSet) { c.Patterns = nil }), &current)

	assert.Empty(t, got.Ignore)
}

func TestSetIgnorePatterns_TheListIsCopiedNotShared(t *testing.T) {
	current := ownedFixture(t)
	cmd := setIgnoreOf(t, func(*command.IgnoreSet) {})

	got := applied(t, cmd, &current)
	cmd.Patterns[0] = "changed"

	assert.Equal(t, "build/", got.Ignore["repo"][0])
}

func TestSetIgnorePatterns_Refusals(t *testing.T) {
	current := ownedFixture(t)
	noPath := ownedFixture(t)
	noPath.Folders[0].Path = ""
	tests := []struct {
		name   string
		change func(*command.IgnoreSet)
		want   problem.Code
	}{
		{"unknown folder", func(c *command.IgnoreSet) { c.ID = "nope" }, problem.NotFound},
		{"another owner", func(c *command.IgnoreSet) { c.Owner = extensionOwner(t, "flow") }, problem.Forbidden},
		{"the user", func(c *command.IgnoreSet) { c.Owner = folder.UserOwner() }, problem.Forbidden},
		{"path not reachable", func(c *command.IgnoreSet) { c.Paths = allowedPaths{} }, problem.Forbidden},
		{"no path checker", func(c *command.IgnoreSet) { c.Paths = nil }, problem.Forbidden},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			refusedWith(t, setIgnoreOf(t, tc.change), &current, tc.want)
		})
	}
	t.Run("folder with no path", func(t *testing.T) {
		refusedWith(t, setIgnoreOf(t, func(*command.IgnoreSet) {}), &noPath, problem.Forbidden)
	})
}

func TestSetIgnorePatterns_ARefusedPushKeepsThePreviousList(t *testing.T) {
	current := ownedFixture(t)
	tooMany := make([]string, 1001)

	got := setIgnoreOf(t, func(c *command.IgnoreSet) { c.Patterns = tooMany }).EmitEvent(&current)

	assert.Equal(t, current.Ignore, got.Ignore)
}

func TestSetIgnorePatterns_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := command.IgnoreSet{Space: testSpace}

	assert.Equal(t, testSpace, cmd.AggregateID())
	assert.Equal(t, "folder.ignore-set."+testSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}
