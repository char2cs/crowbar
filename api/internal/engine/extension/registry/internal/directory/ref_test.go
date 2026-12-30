package directory_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/directory"
)

func TestRefsMatchOnNameAndMajorWithMinorAtLeastRequested(t *testing.T) {
	tests := []struct {
		name      string
		provided  string
		requested string
		matches   bool
	}{
		{"equal", forge12, forge12, true},
		{"newer minor", forge12, forge10, true},
		{"older minor", forge10, forge12, false},
		{"newer patch", forge + "@1.0.2", forge10, true},
		{"other major", forge20, forge10, false},
		{"other name", "crowbar:other/x@1.2.0", forge10, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			held := directory.New()
			held.Activating.Serve(offering("alpha", tt.provided), record.Position{})

			_, err := held.Routing.Route(tt.requested)

			assert.Equal(t, tt.matches, err == nil)
		})
	}
}
