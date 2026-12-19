package action_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
)

func TestTargetIDs(t *testing.T) {
	assert.Equal(t, []string{"m", "n"}, action.ModalIDs([]document.Modal{{ID: "m"}, {ID: "n"}}))
	assert.Equal(t, []string{"t"}, action.TabIDs([]document.IDETab{{ID: "t"}}))
	assert.Equal(t, []string{"s"}, action.SidebarIDs([]document.Sidebar{{ID: "s"}}))
	assert.Empty(t, action.ModalIDs(nil))
}
