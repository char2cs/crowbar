package safemode_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inflight"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/safemode"
)

func TestBlame(t *testing.T) {
	running := inflight.Marker{IDs: []domain.ExtensionID{git, other}}
	tests := []struct {
		name   string
		marker inflight.Marker
		crash  string
		expect []domain.ExtensionID
	}{
		{
			name:   "wacogo frame",
			marker: running,
			crash:  "goroutine 1:\ngithub.com/partite-ai/wacogo/component.(*Instance).Call",
			expect: []domain.ExtensionID{git, other},
		},
		{
			name:   "wazero frame",
			marker: running,
			crash:  "github.com/tetratelabs/wazero/internal/engine.call",
			expect: []domain.ExtensionID{git, other},
		},
		{
			name:   "fatal elsewhere",
			marker: running,
			crash:  "fatal error: concurrent map writes\nmain.main()",
		},
		{name: "oom kill leaves no trace", marker: running},
		{
			name:   "clean exit blames nobody",
			marker: inflight.Marker{Clean: true},
			crash:  "github.com/partite-ai/wacogo/component.call",
		},
		{
			name:   "nothing in flight",
			marker: inflight.Marker{},
			crash:  "github.com/partite-ai/wacogo/component.call",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := safemode.Blame(tt.marker, []byte(tt.crash))
			require.ElementsMatch(t, tt.expect, got)
		})
	}
}
