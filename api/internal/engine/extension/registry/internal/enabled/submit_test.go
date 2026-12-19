package enabled_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func TestDeclaresSubmit(t *testing.T) {
	entry := contribution.Entry{ID: "alpha", Contributions: contribution.Set{
		Actions:  []contribution.Action{{ID: "alpha.submit", Surface: "row", Placement: "menu", Label: "Submit", On: "always"}},
		Handlers: []string{"alpha.handler"},
		Commands: []contribution.Command{{ID: "alpha.command", Title: "Command", When: "space"}},
	}}
	tests := []struct {
		name      string
		disabled  bool
		extension domainextension.ID
		submit    string
		want      bool
	}{
		{"an action id", false, "alpha", "alpha.submit", true},
		{"a handler id", false, "alpha", "alpha.handler", true},
		{"a command id", false, "alpha", "alpha.command", true},
		{"an undeclared id", false, "alpha", "alpha.other", false},
		{"a disabled extension", true, "alpha", "alpha.submit", false},
		{"an unknown extension", false, "ghost", "alpha.submit", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var entries []contribution.Entry
			if !tt.disabled {
				entries = append(entries, entry)
			}

			got, err := enabling(t, entries...).DeclaresSubmit(context.Background(), tt.extension, tt.submit)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
