package spawnarg_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnarg"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/stretchr/testify/assert"
)

func TestStepArgs_NonStringValuesAreRenderedAsText(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{name: "integer", value: 42, want: "42"},
		{name: "boolean", value: true, want: "true"},
		{name: "nil", value: nil, want: ""},
		{name: "string", value: "{segid}", want: "SEG"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			args := spawnarg.StepArgs{Raw: map[string]any{"positional": tc.value}, Ctx: template.Values{Segid: "SEG"}}

			assert.Equal(t, tc.want, args.String("positional"))
		})
	}
}

func TestStepArgs_PresentReportsDeclaredKeys(t *testing.T) {
	args := spawnarg.StepArgs{Raw: map[string]any{"set": nil}}

	assert.True(t, args.Present("set"))
	assert.False(t, args.Present("absent"))
}
