package open_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/open"
)

func TestHostCommands(t *testing.T) {
	assert.Equal(t, []string{"tabs.openFile", "tabs.newTerminal"}, open.HostCommands())
}
