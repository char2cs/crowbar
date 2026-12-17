package contribution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func TestOpens(t *testing.T) {
	got, _ := read(t)
	commands := got.Entry.Contributions.Commands

	assert.Equal(t, &contribution.Opens{
		Modal:   "discard",
		OnClose: "git.discard-done",
		When:    "work-at-risk",
	}, actionByID(t, "git.discard").Opens)
	assert.Equal(t, &contribution.Opens{
		NewThread: &contribution.NewThreadOpen{Mode: "import"},
	}, actionByID(t, "git.import").Opens)
	assert.Equal(t, &contribution.Opens{IDETab: "review"}, commands[0].Opens)
	assert.Equal(t, &contribution.Opens{Sidebar: "changes"}, commands[1].Opens)
}
