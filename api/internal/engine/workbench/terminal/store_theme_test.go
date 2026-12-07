package terminal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func TestStoreTheme_TableName(t *testing.T) {
	assert.Equal(t, "terminal_theme", terminal.StoreTheme{}.TableName())
}
