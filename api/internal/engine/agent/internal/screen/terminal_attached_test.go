package screen_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
)

func TestNewTerminalAttached(t *testing.T) {
	views := binding.NewAttached[*spawn.AliasDescriptor]()
	views.Set("attached", binding.AttachedView[*spawn.AliasDescriptor]{TerminalSessionID: "s1"})
	terminals := screen.NewTerminalAttached(views)
	tests := []struct {
		name    string
		runner  string
		session string
		found   bool
	}{
		{"a runner with a terminal view has its session", "attached", "s1", true},
		{"a runner without a terminal view has none", "r1", "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			session, ok := terminals.TerminalSession(tc.runner)

			assert.Equal(t, tc.found, ok)
			assert.Equal(t, tc.session, session)
		})
	}
}
