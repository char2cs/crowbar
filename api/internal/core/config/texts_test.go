package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/config"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/prompt"
)

var (
	_ prompt.Texts   = config.Texts{}
	_ prompt.Handoff = config.Texts{}
)

func TestTexts_ExposeEachPrompt(t *testing.T) {
	texts := config.NewTexts(config.Prompts{
		CapabilitiesInstruction: "caps",
		ThreadLineage:           "lineage",
		HandoffWrapper:          "wrapper",
		HandoffResumeWrapper:    "resume",
		HandoffPointer:          "pointer",
	})
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"pointer", texts.HandoffPointer(), "pointer"},
		{"capabilities", texts.CapabilitiesInstruction(), "caps"},
		{"wrapper", texts.Wrapper(), "wrapper"},
		{"resume", texts.ResumeWrapper(), "resume"},
		{"lineage", texts.Lineage(), "lineage"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.got)
		})
	}
}
