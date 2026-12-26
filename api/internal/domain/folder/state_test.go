package folder_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestState(t *testing.T) {
	tests := []struct {
		name string
		got  folder.State
		want folder.State
	}{
		{"ready", folder.Ready(), folder.State{Kind: folder.StateReady}},
		{"busy keeps its operation", folder.Busy("op-1"), folder.State{Kind: folder.StateBusy, Operation: "op-1"}},
		{"failed keeps its reason", folder.Failed("timed out"), folder.State{Kind: folder.StateFailed, Reason: "timed out"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.got)
		})
	}
}
