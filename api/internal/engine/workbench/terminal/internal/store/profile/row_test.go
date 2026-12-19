package profile

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRow_TableName(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{name: "table", want: "terminal_profiles"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, Row{}.TableName()) })
	}
}

func TestRow_JSON(t *testing.T) {
	tests := []struct {
		name string
		row  Row
		want string
	}{
		{
			name: "empty optionals are omitted",
			row:  Row{ID: "p", Name: "n", StartupCommands: Commands{"a"}},
			want: `{"id":"p","name":"n","startupCommands":["a"]}`,
		},
		{
			name: "every field is kept",
			row:  Row{ID: "p", Name: "n", Shell: "sh", StartupDirectory: "/w", StartupCommands: Commands{}, Icon: "i", Color: "c"},
			want: `{"id":"p","name":"n","shell":"sh","startupDirectory":"/w","startupCommands":[],"icon":"i","color":"c"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := json.Marshal(tt.row)
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(encoded))
		})
	}
}
