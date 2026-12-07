package terminal_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func TestStoreProfile_TableName(t *testing.T) {
	assert.Equal(t, "terminal_profiles", terminal.StoreProfile{}.TableName())
}

func TestStoreProfile_JSONOmitsEmptyOptionals(t *testing.T) {
	encoded, err := json.Marshal(terminal.StoreProfile{ID: "p", Name: "n", StartupCommands: terminal.StoreCommands{"a"}})
	require.NoError(t, err)

	assert.JSONEq(t, `{"id":"p","name":"n","startupCommands":["a"]}`, string(encoded))
}
