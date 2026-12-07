package toolset_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

func TestExtension_Served(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*toolset.Extension)
		want   bool
	}{
		{name: "enabled granted with tools", mutate: func(*toolset.Extension) {}, want: true},
		{name: "disabled", mutate: func(e *toolset.Extension) { e.Enabled = false }},
		{name: "ungranted", mutate: func(e *toolset.Extension) { e.Granted = false }},
		{name: "no tools", mutate: func(e *toolset.Extension) { e.Tools = []mcp.Tool{} }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			extension := served("git")
			tc.mutate(&extension)
			lister := toolset.New(fakeRegistry{extensions: []toolset.Extension{extension}}, fakeSwitch{on: true})

			names, err := lister.Names(t.Context(), "runner-1", "claude")

			require.NoError(t, err)
			assert.Equal(t, tc.want, len(names) == 2)
		})
	}
}
