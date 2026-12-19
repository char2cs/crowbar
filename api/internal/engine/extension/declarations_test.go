package extension_test

import (
	"testing"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

func TestDeclarations(t *testing.T) {
	tests := []struct {
		name       string
		owner      domainextension.ID
		panel      string
		event      string
		wantPanel  bool
		wantSchema bool
	}{
		{"what the package declares", demoID, "side", "demo.changed", true, true},
		{"a panel and an event nobody declared", demoID, "other", "demo.other", false, false},
		{"an extension that is not installed", "absent", "side", "absent.changed", false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.install(t)
			declared := extension.NewDeclarations(r.reg)

			schema, hasSchema := declared.Schema(tt.owner, tt.event)

			require.Equal(t, tt.wantPanel, declared.Owns(tt.owner, tt.panel))
			require.Equal(t, tt.wantSchema, hasSchema)
			require.Equal(t, tt.wantSchema, len(schema) > 0)
		})
	}
}
