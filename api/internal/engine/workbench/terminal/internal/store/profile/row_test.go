package profile

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRow_TableName(t *testing.T) {
	assert.Equal(t, "terminal_profiles", Row{}.TableName())
}

func TestRow_JSONOmitsEmptyOptionals(t *testing.T) {
	encoded, err := json.Marshal(Row{ID: "p", Name: "n", StartupCommands: Commands{"a"}})
	require.NoError(t, err)

	assert.JSONEq(t, `{"id":"p","name":"n","startupCommands":["a"]}`, string(encoded))
}
