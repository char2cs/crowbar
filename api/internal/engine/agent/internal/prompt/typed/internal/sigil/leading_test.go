package sigil_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed/internal/sigil"
)

func TestLeadingReturnsTheProvidersSigils(t *testing.T) {
	tests := []struct {
		name       string
		submit     *descriptor.PromptSubmitSpec
		wantChars  []string
		wantEscape string
	}{
		{"no prompt submit", nil, nil, ""},
		{"no sigils", &descriptor.PromptSubmitSpec{}, nil, ""},
		{
			"with sigils",
			&descriptor.PromptSubmitSpec{LeadingSigils: &descriptor.LeadingSigilsSpec{Chars: []string{"/", "!"}, Escape: "\\"}},
			[]string{"/", "!"},
			"\\",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := &descriptor.Descriptor{}
			d.Presentation.PromptSubmit = tc.submit

			chars, escape := sigil.Leading(d)

			assert.Equal(t, tc.wantChars, chars)
			assert.Equal(t, tc.wantEscape, escape)
		})
	}
}
