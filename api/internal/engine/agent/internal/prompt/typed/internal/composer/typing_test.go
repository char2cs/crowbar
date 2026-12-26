package composer_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed/internal/composer"
)

func TestTypingReturnsTheTypeSpecOnlyWhereTheProviderHasOne(t *testing.T) {
	spec := &descriptor.PromptTypeSpec{AcceptsDuring: []string{"turn"}}
	tests := []struct {
		name   string
		submit *descriptor.PromptSubmitSpec
		want   *descriptor.PromptTypeSpec
	}{
		{"no prompt submit", nil, nil},
		{"no type spec", &descriptor.PromptSubmitSpec{}, nil},
		{"with a type spec", &descriptor.PromptSubmitSpec{Type: spec}, spec},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := &descriptor.Descriptor{}
			d.Presentation.PromptSubmit = tc.submit

			got, ok := composer.Typing(d)

			assert.Equal(t, tc.want != nil, ok)
			assert.Same(t, tc.want, got)
		})
	}
}
