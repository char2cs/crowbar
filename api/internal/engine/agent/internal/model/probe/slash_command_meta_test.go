package probe_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/probe"

	"github.com/stretchr/testify/assert"
)

func TestSlashCommandMetaFrontField(t *testing.T) {
	tests := []struct {
		name string
		line string
		want probe.SlashCommandMeta
	}{
		{name: "name", line: "name: stem", want: probe.SlashCommandMeta{Name: "stem"}},
		{name: "description is unquoted", line: `description: "does things"`, want: probe.SlashCommandMeta{Description: "does things"}},
		{name: "another key is ignored", line: "model: x"},
		{name: "a line without a colon is ignored", line: "plain"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var meta probe.SlashCommandMeta

			meta.FrontField(tc.line)

			assert.Equal(t, tc.want, meta)
		})
	}
}
