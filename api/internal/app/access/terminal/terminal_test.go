package terminal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/access/terminal"
)

func TestNew_WiresEveryRole(t *testing.T) {
	got := terminal.New(nil, nil, nil, nil, nil, nil, nil, nil)

	assert.NotNil(t, got.Launcher)
	assert.NotNil(t, got.Roster)
	assert.NotNil(t, got.Reaper)
	assert.NotNil(t, got.Attachment)
	assert.NotNil(t, got.Theme)
	assert.NotNil(t, got.Profiles)
	assert.NotNil(t, got.Editor)
}
